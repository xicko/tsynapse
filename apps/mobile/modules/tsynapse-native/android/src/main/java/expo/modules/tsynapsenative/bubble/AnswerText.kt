package expo.modules.tsynapsenative.bubble

import android.graphics.Typeface
import android.text.SpannableStringBuilder
import android.text.Spanned
import android.text.style.LeadingMarginSpan
import android.text.style.QuoteSpan
import android.text.style.StyleSpan
import android.text.style.TypefaceSpan
import org.commonmark.node.Block
import org.commonmark.node.BlockQuote
import org.commonmark.node.Code
import org.commonmark.node.Document
import org.commonmark.node.Emphasis
import org.commonmark.node.FencedCodeBlock
import org.commonmark.node.HardLineBreak
import org.commonmark.node.Heading
import org.commonmark.node.HtmlBlock
import org.commonmark.node.HtmlInline
import org.commonmark.node.Image
import org.commonmark.node.IndentedCodeBlock
import org.commonmark.node.Link
import org.commonmark.node.LinkReferenceDefinition
import org.commonmark.node.ListBlock
import org.commonmark.node.ListItem
import org.commonmark.node.Node
import org.commonmark.node.OrderedList
import org.commonmark.node.SoftLineBreak
import org.commonmark.node.StrongEmphasis
import org.commonmark.node.Text
import org.commonmark.node.ThematicBreak
import org.commonmark.parser.Parser

private const val MOST_OPEN_BLOCKS = 17
private const val MOST_SPANS = 400
private const val BULLET = "•  "
private const val RULE = "———"
private const val PICTURE = "Picture"
private val DEVICE_PAGE = Regex("tsynapse://devices/[A-Za-z0-9_.-]{1,64}")

private val parser = Parser.builder().maxOpenBlockParsers(MOST_OPEN_BLOCKS).build()

internal fun drawAnswer(text: String, quoteColor: Int, widthOf: (String) -> Float): CharSequence =
  AnswerDrawing(quoteColor, widthOf).draw(parser.parse(text))

private class AnswerDrawing(private val quoteColor: Int, private val widthOf: (String) -> Float) {
  private val drawn = SpannableStringBuilder()
  private val starts = ArrayDeque<Int>()
  private val numbers = ArrayDeque<Int?>()
  private var spans = 0

  fun draw(document: Node): CharSequence {
    var node: Node? = document
    while (node != null) {
      enter(node)
      node = node.firstChild ?: nextAfter(node)
    }
    return drawn
  }

  private fun nextAfter(finished: Node): Node? {
    var node: Node? = finished
    while (node != null) {
      leave(node)
      node.next?.let { return it }
      node = node.parent
    }
    return null
  }

  private fun enter(node: Node) {
    if (node is Block && node.previous != null) drawn.append(if (isClose(node)) "\n" else "\n\n")
    starts.addLast(drawn.length)
    when (node) {
      is ListBlock -> numbers.addLast((node as? OrderedList)?.let { it.markerStartNumber ?: 1 })
      is ListItem -> drawn.append(nextMarker())
      is Text -> write(node.literal)
      is Code -> write(node.literal)
      is HtmlInline -> write(node.literal)
      is HtmlBlock -> write(node.literal)
      is FencedCodeBlock -> write(node.literal.trimEnd('\n'))
      is IndentedCodeBlock -> write(node.literal.trimEnd('\n'))
      is LinkReferenceDefinition -> write("[${node.label}]: ${node.destination}")
      is SoftLineBreak, is HardLineBreak -> drawn.append('\n')
      is ThematicBreak -> drawn.append(RULE)
    }
  }

  private fun leave(node: Node) {
    val start = starts.removeLast()
    when (node) {
      is Heading, is StrongEmphasis -> mark(StyleSpan(Typeface.BOLD), start)

      is Emphasis -> mark(StyleSpan(Typeface.ITALIC), start)

      is Code, is FencedCodeBlock, is IndentedCodeBlock -> mark(TypefaceSpan("monospace"), start)

      is BlockQuote -> mark(QuoteSpan(quoteColor), start)

      is Link -> if (drawn.length == start || !DEVICE_PAGE.matches(node.destination)) writeAddress(node.destination, start)

      is Image -> {
        if (drawn.length == start) drawn.append(PICTURE)
        writeAddress(node.destination, start)
      }

      is ListItem -> indent(start)

      is ListBlock -> numbers.removeLast()
    }
  }

  private fun isClose(block: Block): Boolean {
    val list = if (block is ListItem) block.parent else (block.parent as? ListItem)?.parent
    return (list as? ListBlock)?.isTight == true
  }

  private fun nextMarker(): String {
    val number = numbers.removeLast()
    numbers.addLast(number?.plus(1))
    return if (number == null) BULLET else "$number. "
  }

  private fun write(text: String) {
    drawn.append(revealHidden(text))
  }

  private fun writeAddress(address: String, start: Int) {
    val shown = revealHidden(address)
    if (drawn.length - start != shown.length || !drawn.endsWith(shown)) drawn.append(" (").append(shown).append(')')
  }

  private fun indent(start: Int) {
    val markerEnd = if (drawn.startsWith(BULLET, start)) start + BULLET.length else drawn.indexOf(". ", start) + 2
    val width = widthOf(drawn.substring(start, markerEnd)).toInt()
    val firstEnd = drawn.indexOf('\n', start).takeIf { it >= 0 } ?: drawn.length
    mark(LeadingMarginSpan.Standard(0, width), start, firstEnd)
    mark(LeadingMarginSpan.Standard(width), firstEnd + 1)
  }

  private fun mark(span: Any, start: Int, end: Int = drawn.length) {
    if (start >= end || spans >= MOST_SPANS) return
    spans += 1
    drawn.setSpan(span, start, end, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
  }
}
