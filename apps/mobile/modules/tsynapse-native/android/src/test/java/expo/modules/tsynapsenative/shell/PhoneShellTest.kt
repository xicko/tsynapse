package expo.modules.tsynapsenative.shell

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

private const val PATIENCE = 5L

class PhoneShellTest {
  private val line = FakeLine()
  private val shell = PhoneShell("1", 0, line)
  private val working = thread(isDaemon = true) { shell.work() }

  @After
  fun end() {
    shell.close()
    working.join(TimeUnit.SECONDS.toMillis(PATIENCE))
    assertTrue("the thread goes on", !working.isAlive)
    assertTrue(line.isReleased)
  }

  @Test
  fun `shows its output and takes what is typed`() {
    val viewer = FakeViewer()
    shell.join(viewer)
    line.print("$ ")
    assertEquals("$ ", viewer.next())
    shell.type("ls\n".toByteArray())
    assertEquals("ls\n", line.typed.poll(PATIENCE, TimeUnit.SECONDS))
  }

  @Test
  fun `waits for a viewer that does not follow and runs on without one`() {
    val slow = FakeViewer()
    shell.join(slow)
    val part = "x".repeat(16 * 1024)
    repeat(17) { line.print(part) }
    repeat(16) { slow.next() }
    assertEquals(1, line.waitUntilNobodyReads())
    shell.acknowledge(slow, part.length.toLong())
    slow.next()
    shell.leave(slow)
    repeat(40) { line.print(part) }
    line.waitUntilEmpty()
    assertNull(slow.shown.poll())
  }

  @Test
  fun `gives everything before it tells of the end`() {
    val viewer = FakeViewer()
    shell.join(viewer)
    line.print("bye")
    shell.hasExited(3)
    assertEquals("bye", viewer.next())
    assertEquals("ended 3", viewer.next())
    working.join(TimeUnit.SECONDS.toMillis(PATIENCE))
    assertNull(shell.join(FakeViewer()))
  }

  @Test
  fun `closing ends the program and has no code`() {
    val viewer = FakeViewer()
    shell.join(viewer)
    shell.close()
    assertEquals("ended null", viewer.next())
    assertTrue(line.isHungUp)
  }

  @Test
  fun `a second viewer takes it over and the first one no longer counts`() {
    val first = FakeViewer()
    shell.join(first)
    line.print("one")
    assertEquals("one", first.next())
    val second = FakeViewer()
    assertEquals("one", shell.join(second)?.output?.decodeToString())
    assertEquals("replaced", first.next())
    shell.leave(first)
    line.print("two")
    assertEquals("two", second.next())
  }

  private class FakeViewer : ShellViewer {
    val shown = LinkedBlockingQueue<String>()

    fun next(): String? = shown.poll(PATIENCE, TimeUnit.SECONDS)

    override fun shown(output: ByteArray) = shown.put(output.decodeToString())

    override fun replaced() = shown.put("replaced")

    override fun ended(exitCode: Int?) = shown.put("ended $exitCode")
  }
}
