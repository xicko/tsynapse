package expo.modules.tsynapsenative.root

import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

private const val SAY_PID = "echo $$ >'PID'"

class RootShellTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val app = AppOnPhone("com.example.app", 10_354)
  private val su by lazy { FakeSu(folder.root) }
  private val shell by lazy { su.shell() }

  private fun ask(command: RootCommand = RootCommand.hello, with: RootShell = shell) = runBlocking { with.run(command) }

  private fun script(text: String, vararg words: String) = RootCommand.wirelessAdb(text.toByteArray(), words.toList())

  private fun isRunning(pid: String) =
    ProcessBuilder("kill", "-0", pid).redirectErrorStream(true).start().waitFor() == 0

  private fun remember(pidOf: String) = SAY_PID.replace("PID", su.file(pidOf).path)

  private fun waitForEnd(name: String) {
    val pid = su.file(name).readText().trim()
    waitUntil("it has ended") { !isRunning(pid) }
  }

  @Test
  fun `hands over the script and the words as they are`() {
    su.agrees()
    assertEquals(
      RootAnswer.Finished(0, listOf("[open]", "[it's; \$(reboot)]", "[]")),
      ask(script("for word; do echo \"[\$word]\"; done\n", "open", "it's; \$(reboot)", "")),
    )
  }

  @Test
  fun `tells how a command ended and what it said, also without a last line break`() {
    su.agrees()
    assertEquals(RootAnswer.Finished(7, listOf("out", "err")), ask(script("echo out; printf err >&2; exit 7")))
    assertEquals(RootAnswer.Finished(0, emptyList()), ask(script(":")))
    assertEquals(RootAnswer.Finished(0, listOf("a", "")), ask(script("echo a; echo")))
  }

  @Test
  fun `a command that this Android does not know has failed`() {
    su.agrees()
    val answer = ask(RootCommand.keepPermissions(app)) as RootAnswer.Finished
    assertEquals(127, answer.code)
    assertEquals(RootResult.FAILED, RootResult.of(answer))
    assertEquals(RootAnswer.Finished(0, listOf("0")), ask())
  }

  @Test
  fun `one question to Magisk is enough for many commands`() {
    su.agrees()
    repeat(5) { assertEquals(RootAnswer.Finished(0, listOf("0")), ask()) }
    assertEquals(1, su.timesAsked)
  }

  @Test
  fun `commands wait for each other`() = runBlocking {
    su.agrees()
    val steps = su.file("steps").path
    val slow = script("echo in >>'$steps'; sleep 0.2; echo out >>'$steps'")
    List(3) { async { shell.run(slow) } }.awaitAll()
    assertEquals(List(3) { listOf("in", "out") }.flatten(), su.file("steps").readLines())
  }

  @Test
  fun `a command cannot take the words of the next one`() {
    su.agrees()
    ask(script("cat"))
    assertEquals(RootAnswer.Finished(0, listOf("0")), ask())
  }

  @Test
  fun `gives nothing of the app to root except what a program of Android needs to start`() {
    su.agrees()
    val needed = setOf("PATH", "BOOTCLASSPATH", "ANDROID_ART_ROOT")
    val environment = needed.associateWith { System.getenv(it) ?: "of Android" } + ("SECRET" to "of the app")
    val names = (ask(script("env"), su.shell(environment = environment)) as RootAnswer.Finished).lines.map { it.substringBefore("=") }
    assertEquals(needed, names.toSet() - setOf("PWD", "OLDPWD", "SHLVL", "_", "__CF_USER_TEXT_ENCODING"))
  }

  @Test
  fun `a no is an answer`() {
    su.refuses()
    assertEquals(RootAnswer.Refused, ask())
  }

  @Test
  fun `a phone without su has no root`() {
    assertFalse(shell.isAvailable)
    assertEquals(RootAnswer.Refused, ask())
    su.file("su").writeText("#!/bin/sh\n")
    assertFalse(shell.isAvailable)
  }

  @Test
  fun `an su that cannot start is a no`() {
    su.does("")
    su.file("su").writeText("#!/no/such/shell\n")
    assertTrue(shell.isAvailable)
    assertEquals(RootAnswer.Refused, ask())
  }

  @Test
  fun `waits for an answer that comes late`() {
    su.agrees()
    su.does("sleep 1\n${su.file("su").readText()}")
    assertEquals(RootAnswer.Finished(0, listOf("0")), ask())
  }

  @Test
  fun `stops waiting for a question that nobody answers`() {
    su.does("${remember("pid")}\nexec sleep 60")
    val before = System.nanoTime()
    assertEquals(RootAnswer.Silence, ask(with = su.shell(questionMillis = 500)))
    assertTrue(System.nanoTime() - before < 20_000_000_000)
    waitForEnd("pid")
  }

  @Test
  fun `takes the question away when nobody waits for the answer any more`() = runBlocking {
    su.does("${remember("pid")}\nexec sleep 60")
    val asking = launch { shell.run(RootCommand.hello) }
    while (!su.file("pid").exists() || su.file("pid").readText().isBlank()) delay(10)
    asking.cancelAndJoin()
    waitForEnd("pid")
  }

  @Test
  fun `a shell that dies in the middle of a command does not run it twice`() {
    su.agrees()
    val runs = su.file("runs").path
    assertEquals(RootAnswer.Broken, ask(script("echo run >>'$runs'; kill -9 \$PPID; sleep 0.2")))
    assertEquals(listOf("run"), su.file("runs").readLines())
    assertEquals(RootAnswer.Finished(0, listOf("0")), ask())
    assertEquals(2, su.timesAsked)
  }

  @Test
  fun `a shell that died between two commands is opened again`() {
    su.agrees()
    ask(script("echo \$PPID >'${su.file("pid").path}'"))
    val pid = su.file("pid").readText().trim()
    ProcessBuilder("kill", "-9", pid).start().waitFor()
    waitUntil("the shell has ended") { !isRunning(pid) }
    assertEquals(RootAnswer.Finished(0, listOf("0")), ask())
    assertEquals(2, su.timesAsked)
  }

  @Test
  fun `closes itself after a quiet while and opens again`() {
    su.agrees()
    val shell = su.shell(quietMillis = 200)
    ask(script("echo \$PPID >'${su.file("pid").path}'"), shell)
    waitForEnd("pid")
    assertEquals(RootAnswer.Finished(0, listOf("0")), ask(with = shell))
    assertEquals(2, su.timesAsked)
  }
}
