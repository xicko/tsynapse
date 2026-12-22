package expo.modules.tsynapsenative

import android.app.Activity
import android.app.Application.ActivityLifecycleCallbacks
import android.os.Bundle
import com.facebook.react.ReactActivity

internal class ScreenOverlap(
  private val isAppScreen: (Activity) -> Boolean = { it is ReactActivity },
  private val reload: () -> Unit,
) : ActivityLifecycleCallbacks {
  private val open = mutableSetOf<Activity>()

  override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) {
    if (isAppScreen(activity)) open += activity
  }

  override fun onActivityDestroyed(activity: Activity) {
    if (open.remove(activity) && open.isNotEmpty()) reload()
  }

  override fun onActivityStarted(activity: Activity) = Unit

  override fun onActivityResumed(activity: Activity) = Unit

  override fun onActivityPaused(activity: Activity) = Unit

  override fun onActivityStopped(activity: Activity) = Unit

  override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit
}
