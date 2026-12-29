package expo.modules.tsynapsenative.shell

import org.junit.Assert.assertEquals
import org.junit.Test

private const val EDITOR = "\u001b[?1049h\u001b[?1h\u001b=\u001b[?2004h\u001b[?1002h\u001b[?1006h"

class ScreenModesTest {
  private fun after(output: String) = ScreenModes().apply { follow(output) }.toString()

  @Test
  fun `a program that fills the screen is known until its end`() {
    assertEquals("\u001b[?2004h\u001b[?1049h\u001b[?1006h\u001b[?1002h\u001b=\u001b[?1h", after(EDITOR))
    val end = "\u001b[?1006l\u001b[?1002l\u001b[?2004l\u001b[?1l\u001b>\u001b[?1049l"
    assertEquals("", after(EDITOR + end))
  }

  @Test
  fun `what is on without a program counts only when it is off`() {
    assertEquals("\u001b[?25l\u001b[?7l", after("\u001b[?7;25l"))
    assertEquals("", after("\u001b[?7;25l\u001b[?7;25h"))
  }

  @Test
  fun `resets and unknown numbers`() {
    assertEquals("\u001b[?1h", after("$EDITOR\u001bc\u001b[?1h"))
    assertEquals("\u001b[?1049h\u001b[?1006h\u001b[?1002h", after("$EDITOR\u001b[!p"))
    assertEquals("", after("\u001b[?2026h\u001b[?99999999999999h\u001b[4h plain \u001b[1mtext"))
  }
}
