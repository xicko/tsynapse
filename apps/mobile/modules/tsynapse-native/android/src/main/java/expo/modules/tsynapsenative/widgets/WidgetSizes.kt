package expo.modules.tsynapsenative.widgets

import android.appwidget.AppWidgetManager
import android.os.Build
import android.os.Bundle
import android.util.SizeF
import android.widget.RemoteViews
import androidx.annotation.RequiresApi
import androidx.core.os.BundleCompat

private const val USUAL_WIDTH = 300f
private const val USUAL_HEIGHT = 180f

internal fun Bundle.paintedFor(paint: (size: SizeF) -> RemoteViews): RemoteViews {
  if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
    val sizes = exactSizes()
    if (sizes.isNotEmpty()) return RemoteViews(sizes.associateWith { paint(it) })
  }
  val inPortrait = sizeOf(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH, AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT)
  val inLandscape = sizeOf(AppWidgetManager.OPTION_APPWIDGET_MAX_WIDTH, AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT)
  return RemoteViews(paint(inLandscape), paint(inPortrait))
}

private fun Bundle.sizeOf(width: String, height: String) = SizeF(
  getInt(width).takeIf { it > 0 }?.toFloat() ?: USUAL_WIDTH,
  getInt(height).takeIf { it > 0 }?.toFloat() ?: USUAL_HEIGHT,
)

@RequiresApi(Build.VERSION_CODES.S)
private fun Bundle.exactSizes(): List<SizeF> =
  BundleCompat.getParcelableArrayList(this, AppWidgetManager.OPTION_APPWIDGET_SIZES, SizeF::class.java)
    .orEmpty()
    .distinct()
