package expo.modules.tsynapsenative.widgets

import android.graphics.Bitmap
import android.graphics.Canvas
import android.os.SystemClock
import android.util.SizeF
import android.view.View
import android.view.View.MeasureSpec.EXACTLY
import android.view.View.MeasureSpec.makeMeasureSpec
import android.view.ViewGroup
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.RemoteViews
import android.widget.TextView
import androidx.core.graphics.createBitmap
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.testing.context
import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import java.io.File
import java.util.concurrent.TimeUnit.MINUTES

private val looks = mapOf(
  "light" to "en-notnight-xhdpi",
  "dark" to "en-night-xhdpi",
  "mongolian" to "mn-notnight-xhdpi",
)
private val sizes = listOf(110 to 60, 110 to 110, 180 to 110, 250 to 60, 300 to 180, 380 to 400).map { (width, height) ->
  SizeF(width.toFloat(), height.toFloat())
}
private const val PRESSED_EASILY = 48
private const val ROOM_BELOW_THE_HEADER = 110f

@RunWith(RobolectricTestRunner::class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = [35])
class WidgetPicturesTest {
  private val now = System.currentTimeMillis()
  private val folder = File("build/outputs/widget-pictures").apply { mkdirs() }
  private val problems = mutableListOf<String>()

  private val agents = listOf(
    agent("Fix the login page", "laptop", minutes = 3, waits = true),
    agent("Write the missing tests for the page with the longest name of all", "a-server-with-a-long-name", minutes = 41),
    agent("Нэвтрэх хуудсыг засах", "desk", minutes = 95),
  )

  private fun agent(title: String, computer: String, minutes: Long, waits: Boolean = false) = JSONObject()
    .put("sessionId", title)
    .put("title", title)
    .put("computer", computer)
    .put("since", timestamp(now - MINUTES.toMillis(minutes)))
    .apply { if (waits) put("request", JSONObject()) }

  private fun answer(items: List<JSONObject>) = JSONObject().put("items", JSONArray(items))

  private fun known(source: WidgetSource, items: List<JSONObject>) = WidgetState.Known(source.take(answer(items), now))

  @Test
  fun agents() = everywhere("agents") { painter, size ->
    mapOf(
      "some" to painter.agents(known(WidgetSource.AGENTS, agents), size),
      "none" to painter.agents(known(WidgetSource.AGENTS, emptyList()), size),
      "away" to painter.agents(WidgetState.Known(known(WidgetSource.AGENTS, agents).listing?.copy(missed = true)), size),
      "no-hub" to painter.agents(WidgetState.NoHub, size),
    )
  }

  private fun everywhere(name: String, paint: (WidgetPainter, SizeF) -> Map<String, RemoteViews>) {
    SystemClock.setCurrentTimeMillis(now)
    looks.forEach { (look, qualifiers) ->
      listOf(1f, 1.5f).forEach { fontScale ->
        RuntimeEnvironment.setQualifiers(qualifiers)
        RuntimeEnvironment.setFontScale(fontScale)
        val painter = WidgetPainter(context, opensTheApp = { false }, now = { now })
        sizes.forEach { size ->
          paint(painter, size).forEach { (state, views) ->
            val shown = "$name-$state-${size.width.toInt()}x${size.height.toInt()}-$look-$fontScale"
            draw(views, size, shown)
          }
        }
      }
    }
    assertEquals(emptyList<String>(), problems)
  }

  private fun expect(isRight: Boolean, problem: String) {
    if (!isRight) problems += problem
  }

  private fun draw(views: RemoteViews, size: SizeF, name: String) {
    val density = context.resources.displayMetrics.density
    val width = (size.width * density).toInt()
    val height = (size.height * density).toInt()
    val view = views.apply(context, FrameLayout(context))
    view.measure(makeMeasureSpec(width, EXACTLY), makeMeasureSpec(height, EXACTLY))
    view.layout(0, 0, width, height)
    val bitmap = createBitmap(width, height)
    view.draw(Canvas(bitmap))
    File(folder, "$name.png").outputStream().use { bitmap.compress(Bitmap.CompressFormat.PNG, 100, it) }
    (view as ViewGroup).check(name, density)
    if (size.height >= ROOM_BELOW_THE_HEADER) expect(view.saysSomethingBelowTheHeader(), "$name: is empty below its header")
    if ("-some-" in name && name.endsWith("-1.0")) {
      val title = view.findViewById<TextView>(R.id.tsynapse_widget_title)
      val summary = view.findViewById<TextView>(R.id.tsynapse_widget_summary)
      listOf(title, summary).filter { it.visibility == View.VISIBLE }.forEach {
        expect(!it.isShortened(), "$name: ${describe(it)} is shortened")
      }
    }
  }

  private fun View.saysSomethingBelowTheHeader() =
    findViewById<ViewGroup>(R.id.tsynapse_widget_rows).childCount > 0 ||
      findViewById<View>(R.id.tsynapse_widget_note).visibility == View.VISIBLE

  private fun TextView.isShortened() = layout?.let { it.getEllipsisCount(it.lineCount - 1) > 0 } == true

  private fun ViewGroup.check(name: String, density: Float) {
    (0 until childCount).map(::getChildAt).filter { it.visibility == View.VISIBLE }.forEach { child ->
      val what = "$name: ${describe(child)}"
      expect(child.left >= 0 && child.right <= width && child.top >= 0 && child.bottom <= height, "$what leaves its place")
      if (child is TextView && child.text.isNotEmpty()) {
        expect(child.width > 0 && (child.layout?.height ?: 0) <= child.height, "$what is cut")
      }
      if (child is ImageView && child.hasOnClickListeners()) {
        expect(child.width >= PRESSED_EASILY * density && child.height >= PRESSED_EASILY * density, "$what is too small to press")
      }
      if (child is ViewGroup) child.check(name, density)
    }
  }

  private fun describe(view: View): String =
    (view as? TextView)?.text?.toString() ?: view.contentDescription?.toString() ?: view.javaClass.simpleName
}
