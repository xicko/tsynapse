package expo.modules.tsynapsenative.widgets

import android.content.Context
import android.graphics.Typeface
import android.text.TextPaint
import android.util.SizeF
import android.util.TypedValue
import android.view.View
import android.widget.RemoteViews
import expo.modules.tsynapsenative.R

private const val AROUND_HEADER = 20f
private const val BUTTON = 48f
private const val GAP = 8f
private const val HEIGHT = 48f
private const val TITLE_SIZE = 15f
private const val SUMMARY_SIZE = 13f
private const val TITLE_LINE = 19f

internal class WidgetHeader(
  private val context: Context,
  val title: String,
  val time: String,
  size: SizeF,
  buttons: Int,
) {
  private val room = size.width - AROUND_HEADER - buttons * BUTTON
  private val roomOfTime = if (time.isEmpty()) 0f else GAP + widthOf(time, SUMMARY_SIZE)

  fun say(words: String, frame: RemoteViews) {
    val summary = GAP + widthOf(words, SUMMARY_SIZE)
    val fitsBesideTheTitle = widthOf(title, TITLE_SIZE, Typeface.DEFAULT_BOLD) + summary + roomOfTime <= room
    if (fitsBesideTheTitle) {
      frame.setTextViewText(R.id.tsynapse_widget_summary, words)
      frame.setViewVisibility(R.id.tsynapse_widget_summary, View.VISIBLE)
      return
    }
    frame.setViewVisibility(R.id.tsynapse_widget_summary, View.GONE)
    frame.setTextViewText(R.id.tsynapse_widget_title, words)
    frame.setInt(R.id.tsynapse_widget_title, "setMaxLines", context.linesIn(HEIGHT, TITLE_LINE))
    if (widthOf(words, TITLE_SIZE, Typeface.DEFAULT_BOLD) + roomOfTime > room) {
      frame.setViewVisibility(R.id.tsynapse_widget_time, View.GONE)
    }
  }

  private fun widthOf(words: String, size: Float, font: Typeface = Typeface.DEFAULT): Float {
    val metrics = context.resources.displayMetrics
    val paint = TextPaint().apply {
      textSize = TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_SP, size, metrics)
      typeface = font
    }
    return paint.measureText(words) / metrics.density
  }
}

internal fun Context.linesIn(height: Float, line: Float): Int =
  (height / (line * resources.configuration.fontScale)).toInt().coerceIn(1, 2)
