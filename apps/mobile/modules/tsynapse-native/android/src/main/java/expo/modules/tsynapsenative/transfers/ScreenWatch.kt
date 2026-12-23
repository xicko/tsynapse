package expo.modules.tsynapsenative.transfers

import android.app.Activity
import android.app.Application.ActivityLifecycleCallbacks
import android.os.Bundle

internal class ScreenWatch(private val changed: (isInFront: Boolean) -> Unit) : ActivityLifecycleCallbacks {
  private val shown = mutableSetOf<Activity>()

  override fun onActivityStarted(activity: Activity) {
    val wasHidden = shown.isEmpty()
    shown += activity
    if (wasHidden) changed(true)
  }

  override fun onActivityStopped(activity: Activity) {
    if (shown.remove(activity) && shown.isEmpty()) changed(false)
  }

  override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = Unit

  override fun onActivityResumed(activity: Activity) = Unit

  override fun onActivityPaused(activity: Activity) = Unit

  override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit

  override fun onActivityDestroyed(activity: Activity) = Unit
}
