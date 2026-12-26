package expo.modules.tsynapsenative.bubble

import android.graphics.Color
import android.graphics.Typeface
import android.text.Spanned
import android.text.style.LeadingMarginSpan
import android.text.style.QuoteSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class AnswerTextTest {
  private fun draw(text: String) = drawAnswer(text, Color.GRAY) { it.length * 10f } as Spanned

  private inline fun <reified Span : Any> Spanned.marked(): Map<String, Span> =
    getSpans(0, length, Span::class.java).associateBy { substring(getSpanStart(it), getSpanEnd(it)) }

  @Test
  fun `shows emphasis, headings and code without their marks`() {
    val drawn = draw("# Result\n\nThe **parser** is *slow*, see `parse()`.\n\n```go\nfunc main() {}\n```")
    assertEquals("Result\n\nThe parser is slow, see parse().\n\nfunc main() {}", drawn.toString())
    val styles = drawn.marked<StyleSpan>().mapValues { it.value.style }
    assertEquals(mapOf("Result" to Typeface.BOLD, "parser" to Typeface.BOLD, "slow" to Typeface.ITALIC), styles)
    assertEquals(setOf("parse()", "func main() {}"), drawn.marked<TypefaceSpan>().keys)
  }

  @Test
  fun `lists keep their numbers and stand under each other`() {
    val drawn = draw("Steps:\n\n3. First\n   - inner\n4. Second\n\n- loose\n\n- items\n\n  > quoted")
    assertEquals(
      "Steps:\n\n3. First\n•  inner\n4. Second\n\n•  loose\n\n•  items\n\nquoted",
      drawn.toString(),
    )
    val margins = drawn.marked<LeadingMarginSpan.Standard>()
    assertEquals(0, margins.getValue("3. First").getLeadingMargin(true))
    assertEquals(30, margins.getValue("3. First").getLeadingMargin(false))
    assertEquals(
      "the inner list moves in",
      30,
      margins.getValue("•  inner").let { inner ->
        drawn.getSpans(drawn.getSpanStart(inner), drawn.getSpanEnd(inner), LeadingMarginSpan.Standard::class.java)
          .sumOf { it.getLeadingMargin(true) }
      },
    )
    assertEquals(setOf("quoted"), drawn.marked<QuoteSpan>().keys)
  }

  @Test
  fun `a link says where it leads, and nothing can be tapped`() {
    val drawn = draw("[my bank](https://evil.test) <https://a.test> ![](https://a.test/p.png)\n\n[x]: https://b.test")
    assertEquals(
      "my bank (https://evil.test) https://a.test Picture (https://a.test/p.png)\n\n[x]: https://b.test",
      drawn.toString(),
    )
    assertTrue(drawn.getSpans(0, drawn.length, android.text.style.ClickableSpan::class.java).isEmpty())
  }

  @Test
  fun `a computer that the agent names is only its text`() {
    assertEquals("Look at this computer.", draw("Look at [this computer](tsynapse://devices/nHere1CNTRL).").toString())
    assertEquals(" (tsynapse://devices/nHere1CNTRL)", draw("[](tsynapse://devices/nHere1CNTRL)").toString())
    assertEquals("a (tsynapse://pair?code=1)", draw("[a](tsynapse://pair?code=1)").toString())
  }

  @Test
  fun `HTML stays text, and hidden characters are written out`() {
    assertEquals("<b>no</b>\nnext", draw("<b>no</b>\nnext").toString())
    assertEquals("a\\u{202E}b \\u{200B}", draw("a&#x202E;b `\u200b`").toString())
    assertEquals("x (https://a.test/\\u{202E})", draw("[x](https://a.test/\u202e)").toString())
  }

  @Test
  fun `a table and single lines stay under each other`() {
    val table = "| Name | Size |\n| --- | --- |\n| a | 1 |"
    assertEquals(table, draw(table).toString())
  }

  @Test(timeout = 20_000)
  fun `hostile text is only text`() {
    val length = 64 * 1024
    for (mark in listOf("*a **b ", "> ", "- ", "[", "`", "![](", "1. ", "**a** ", "<a ")) {
      val drawn = draw(mark.repeat(length / mark.length))
      assertTrue(mark, drawn.getSpans(0, drawn.length, Any::class.java).size <= 400)
    }
    val nested = draw("*a **b ".repeat(4_000) + "c** d*".repeat(4_000))
    assertFalse(nested.isEmpty())
  }
}
