package expo.modules.tsynapsenative

import android.app.Activity
import android.app.Application
import android.os.Bundle
import expo.modules.core.interfaces.ReactActivityLifecycleListener

internal class ScreenOverlap(private val oldOnesAreClosing: (Application) -> Unit) : ReactActivityLifecycleListener {
  private val open = mutableSetOf<Activity>()

  override fun onCreate(activity: Activity, savedInstanceState: Bundle?) {
    open += activity
  }

  override fun onDestroy(activity: Activity) {
    if (open.remove(activity) && open.size == 1) oldOnesAreClosing(activity.application)
  }
}
