package expo.modules.tsynapsenative.bubble

import android.view.Gravity
import android.view.LayoutInflater
import android.view.View
import android.view.ViewGroup
import android.widget.LinearLayout
import android.widget.TextView
import expo.modules.tsynapsenative.R

private const val PADDING_DP = 12

internal class LineViews(private val list: LinearLayout) {
  private val shown = LinkedHashMap<Long, View>()

  val isEmpty: Boolean
    get() = shown.isEmpty()

  fun differFrom(lines: List<SessionLine>): Boolean = shown.keys.toList() != lines.map { it.sequence }

  fun show(lines: List<SessionLine>) {
    val wanted = lines.map { it.sequence }.toSet()
    val gone = shown.keys - wanted
    gone.forEach { list.removeView(shown.remove(it)) }
    lines.filter { it.sequence !in shown }.forEach { line ->
      val view = draw(line)
      shown[line.sequence] = view
      list.addView(view)
    }
  }

  fun clear() {
    shown.clear()
    list.removeAllViews()
  }

  private fun draw(line: SessionLine): View {
    val view = LayoutInflater.from(list.context).inflate(R.layout.tsynapse_bubble_line, list, false) as ViewGroup
    val from = view.findViewById<TextView>(R.id.tsynapse_bubble_line_from)
    val text = view.findViewById<TextView>(R.id.tsynapse_bubble_line_text)
    text.text = if (line.kind == LineKind.AGENT) text.drawAnswer(line.text) else revealHidden(line.text)
    from.showIf(line.kind == LineKind.OWNER || line.kind == LineKind.HUB)
    when (line.kind) {
      LineKind.OWNER, LineKind.HUB -> {
        from.setText(if (line.kind == LineKind.OWNER) R.string.tsynapse_bubble_you else R.string.tsynapse_bubble_by_hub)
        text.frame(R.drawable.tsynapse_bubble_field)
        listOf(from, text).forEach { (it.layoutParams as LinearLayout.LayoutParams).gravity = Gravity.END }
      }

      LineKind.PROBLEM -> {
        text.frame(R.drawable.tsynapse_bubble_problem)
        text.setTextColor(list.context.getColor(R.color.tsynapse_bubble_danger))
      }

      LineKind.AGENT -> Unit
    }
    return view
  }

  private fun TextView.drawAnswer(answer: String): CharSequence =
    drawAnswer(answer, context.getColor(R.color.tsynapse_bubble_muted), paint::measureText)

  private fun TextView.frame(background: Int) {
    setBackgroundResource(background)
    val padding = (PADDING_DP * resources.displayMetrics.density).toInt()
    setPadding(padding, padding * 2 / 3, padding, padding * 2 / 3)
  }
}
