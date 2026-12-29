package expo.modules.tsynapsenative.testing

import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.os.Bundle
import android.util.SizeF
import android.view.View
import expo.modules.tsynapsenative.widgets.WidgetSource
import expo.modules.tsynapsenative.widgets.providerOf
import org.junit.Assert.assertTrue
import org.robolectric.Shadows.shadowOf

internal class HomeScreen {
  private val manager = AppWidgetManager.getInstance(context)
  private var newest = 0

  init {
    shadowOf(manager).setAllowedToBindAppWidgets(true)
  }

  fun addWithoutTellingTheApp(source: WidgetSource, height: Float? = null): Int {
    val options = Bundle().apply {
      if (height != null) putParcelableArrayList(AppWidgetManager.OPTION_APPWIDGET_SIZES, arrayListOf(SizeF(300f, height)))
    }
    newest += 1
    assertTrue(manager.bindAppWidgetIdIfAllowed(newest, ComponentName(context, providerOf(source)), options))
    return newest
  }

  fun view(id: Int): View = shadowOf(manager).getViewFor(id)
}
