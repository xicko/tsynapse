package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.waitUntil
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

class RootShellTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val su by lazy { FakeSu(folder.root) }

  private fun shell(patienceMillis: Long = 20_000) = RootShell(su.searchPath, patienceMillis)

  private fun ask(script: String, vararg words: String) =
    runBlocking { shell().run(script.toByteArray(), words.toList()) }

  private fun waitForEnd(name: String) {
    val pid = su.file(name).readText().trim()
    waitUntil("su has ended") {
      ProcessBuilder("kill", "-0", pid).redirectErrorStream(true).start().waitFor() != 0
    }
  }

  @Test
  fun `hands over the script and the words as they are`() {
    su.does(FakeSu.AS_ROOT)
    assertEquals(
      RootAnswer.Finished(listOf("started", "[open]", "[it's; \$(reboot)]", "[]")),
      ask("echo started\nfor word; do echo \"[\$word]\"; done\n", "open", "it's; \$(reboot)", ""),
    )
  }

  @Test
  fun `gives nothing of the app to root except the search path`() {
    su.does(FakeSu.AS_ROOT)
    val answer = ask("echo started\nenv\n") as RootAnswer.Finished
    val names = answer.lines.drop(1).map { it.substringBefore("=") }
    assertTrue("PATH" in names)
    assertEquals(emptySet<String>(), names.toSet() - setOf("PATH", "PWD", "OLDPWD", "SHLVL", "_", "__CF_USER_TEXT_ENCODING"))
  }

  @Test
  fun `a no is an answer`() {
    su.does("echo 'Permission denied' >&2\nexit 13")
    assertEquals(RootAnswer.Refused, ask("echo started\n"))
  }

  @Test
  fun `a phone without su has no root`() {
    assertFalse(shell().isAvailable)
    assertEquals(RootAnswer.Refused, ask("echo started\n"))
    su.file("su").writeText("#!/bin/sh\n")
    assertFalse(shell().isAvailable)
  }

  @Test
  fun `an su that cannot start is a no`() {
    su.does("")
    su.file("su").writeText("#!/no/such/shell\n")
    assertTrue(shell().isAvailable)
    assertEquals(RootAnswer.Refused, ask("echo started\n"))
  }

  @Test
  fun `stops waiting for a question that nobody answers`() {
    su.does("echo $$ >'${su.file("pid").path}'\nexec sleep 60")
    val before = System.nanoTime()
    assertEquals(RootAnswer.Silence, runBlocking { shell(500).run("echo started\n".toByteArray(), listOf("open")) })
    assertTrue(System.nanoTime() - before < 20_000_000_000)
    waitForEnd("pid")
  }

  @Test
  fun `takes the question away when nobody waits for the answer any more`() = runBlocking {
    su.does("echo $$ >'${su.file("pid").path}'\nexec sleep 60")
    val asking = launch { shell().run("echo started\n".toByteArray(), listOf("open")) }
    while (!su.file("pid").exists() || su.file("pid").readText().isBlank()) delay(10)
    asking.cancelAndJoin()
    waitForEnd("pid")
  }
}
