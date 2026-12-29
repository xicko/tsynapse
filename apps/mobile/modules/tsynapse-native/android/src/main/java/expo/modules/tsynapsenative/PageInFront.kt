package expo.modules.tsynapsenative

import android.app.Activity
import android.app.Application.ActivityLifecycleCallbacks
import android.os.Bundle
import com.facebook.react.ReactActivity

internal object PageInFront : ActivityLifecycleCallbacks {
  @Volatile
  private var inFront: Activity? = null

  val isThere: Boolean
    get() = inFront != null

  override fun onActivityResumed(activity: Activity) {
    if (activity is ReactActivity) inFront = activity
  }

  override fun onActivityPaused(activity: Activity) {
    if (activity === inFront) inFront = null
  }

  override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) = Unit

  override fun onActivityStarted(activity: Activity) = Unit

  override fun onActivityStopped(activity: Activity) = Unit

  override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) = Unit

  override fun onActivityDestroyed(activity: Activity) = Unit
}
