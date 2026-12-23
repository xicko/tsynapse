package expo.modules.tsynapsenative.transfers

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class SafeFileNameTest {
  @Test
  fun `gives the same names as the app`() {
    val names = mapOf(
      "report 2026.pdf" to "report 2026.pdf",
      "../../etc/passwd" to "_.._etc_passwd",
      "C:\\temp\\a.txt" to "C__temp_a.txt",
      "100% #1?.txt" to "100_ _1_.txt",
      ".hidden" to "hidden",
      "name. " to "name",
      "line\nbreak\u0000.txt" to "line_break_.txt",
      ".." to "file",
      "   " to "file",
      "зураг 📷.jpg" to "зураг 📷.jpg",
    )
    names.forEach { (name, stored) -> assertEquals(stored, safeFileName(name)) }
  }

  @Test
  fun `a long name keeps its extension and never cuts a character in half`() {
    val stored = safeFileName("${"📷".repeat(100)}.jpeg")
    assertTrue(stored.toByteArray().size <= 200)
    assertEquals("${"📷".repeat(48)}.jpeg", stored)
  }

  @Test
  fun `a long text after the last dot is not an extension`() {
    assertEquals(200, safeFileName("a.${"b".repeat(300)}").length)
  }
}
