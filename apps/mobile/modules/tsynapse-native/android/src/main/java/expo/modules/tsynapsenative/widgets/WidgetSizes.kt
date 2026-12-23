package expo.modules.tsynapsenative.widgets

import android.appwidget.AppWidgetManager
import android.os.Build
import android.os.Bundle
import android.util.SizeF
import android.widget.RemoteViews
import androidx.annotation.RequiresApi
import androidx.core.os.BundleCompat

internal const val USUAL_HEIGHT = 180f

internal fun Bundle.paintedFor(paint: (height: Float) -> RemoteViews): RemoteViews {
  if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
    val sizes = exactSizes()
    if (sizes.isNotEmpty()) return RemoteViews(sizes.associateWith { paint(it.height) })
  }
  val inPortrait = getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT)
  val inLandscape = getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_HEIGHT)
  if (inPortrait <= 0 || inLandscape <= 0) return paint(USUAL_HEIGHT)
  return RemoteViews(paint(inLandscape.toFloat()), paint(inPortrait.toFloat()))
}

@RequiresApi(Build.VERSION_CODES.S)
private fun Bundle.exactSizes(): List<SizeF> =
  BundleCompat.getParcelableArrayList(this, AppWidgetManager.OPTION_APPWIDGET_SIZES, SizeF::class.java)
    .orEmpty()
    .distinct()
