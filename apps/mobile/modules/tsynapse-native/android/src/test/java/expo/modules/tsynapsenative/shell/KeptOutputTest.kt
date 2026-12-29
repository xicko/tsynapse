package expo.modules.tsynapsenative.shell

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class KeptOutputTest {
  private val kept = KeptOutput(most = 100)

  private fun print(text: String) = kept.add(text.toByteArray(), text.length)

  private val Replay.text: String
    get() = output.decodeToString()

  @Test
  fun `gives back everything while it is short`() {
    print("one ")
    kept.allIsSeen()
    print("two")
    val replay = kept.replay()
    assertEquals("one two", replay.text)
    assertEquals(4, replay.seen)
    assertTrue(replay.isComplete)
    assertEquals(0, replay.skipped)
  }

  @Test
  fun `drops the oldest at the start of a line and remembers the modes`() {
    print("\u001b[?1049h")
    repeat(30) { print("line $it\r\n") }
    val replay = kept.replay()
    assertFalse(replay.isComplete)
    assertEquals("\u001b[?1049h", replay.modes)
    assertTrue(replay.text, replay.text.startsWith("\nline "))
    assertTrue(replay.text.endsWith("line 29\r\n"))
    assertTrue(replay.output.size < 200)
    assertEquals(0, replay.seen)
    assertEquals(268L, replay.skipped + replay.output.size)
  }

  @Test
  fun `a mode is not cut in two`() {
    print("x".repeat(97) + "\u001b[?2004h" + "y".repeat(95))
    val replay = kept.replay()
    assertEquals("\u001b[?2004h", replay.modes)
    assertEquals("y".repeat(95), replay.text)
  }
}
