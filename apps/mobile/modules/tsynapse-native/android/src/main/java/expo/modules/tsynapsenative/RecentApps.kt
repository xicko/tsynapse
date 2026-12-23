package expo.modules.tsynapsenative

import android.app.Activity
import android.os.Build
import android.view.WindowManager.LayoutParams.FLAG_SECURE

internal class RecentApps {
  @Volatile
  var hidesContent = false

  fun cameToFront(activity: Activity) = activity.runOnUiThread {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
      activity.setRecentsScreenshotEnabled(!hidesContent)
    } else {
      activity.window.clearFlags(FLAG_SECURE)
    }
  }

  fun goesToBackground(activity: Activity) {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU || !hidesContent) return
    activity.runOnUiThread { activity.window.addFlags(FLAG_SECURE) }
  }
}
