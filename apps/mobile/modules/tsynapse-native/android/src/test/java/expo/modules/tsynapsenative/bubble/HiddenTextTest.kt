package expo.modules.tsynapsenative.bubble

import org.junit.Assert.assertEquals
import org.junit.Test

class HiddenTextTest {
  @Test
  fun `writes out what cannot be seen or changes the direction`() {
    assertEquals("rm \\u{202E}gpj.txt", revealHidden("rm \u202Egpj.txt"))
    assertEquals("a\\u{200B}b\\u{00A0}c\\u{0000}", revealHidden("a\u200Bb\u00A0c\u0000"))
    assertEquals("\\u{E0041}", revealHidden(String(Character.toChars(0xe0041))))
    assertEquals("\\u{D83D}", revealHidden("\uD83D"))
  }

  @Test
  fun `leaves ordinary text, line breaks and pictures alone`() {
    val family = "\uD83D\uDC68\u200D\uD83D\uDC69\u200D\uD83D\uDC67"
    val ordinary = listOf("Grüße\n\tab", "日本語", "\u2764\uFE0F", "1\uFE0F\u20E3", family)
    ordinary.forEach { assertEquals(it, revealHidden(it)) }
    assertEquals("a\nb\\u{000D}c", revealHidden("a\r\nb\rc"))
    assertEquals("a\\u{200D}b", revealHidden("a\u200Db"))
  }

  @Test
  fun `the icon has the first letter or digit of the title`() {
    assertEquals(listOf("F", "4", "Ü", "·"), listOf("fix it", "[42] tests", "«über»", " …").map(::letterOf))
  }
}
