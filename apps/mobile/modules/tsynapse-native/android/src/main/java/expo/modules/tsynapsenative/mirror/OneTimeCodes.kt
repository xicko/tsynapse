package expo.modules.tsynapsenative.mirror

import android.app.AppOpsManager
import android.content.Context
import android.os.Build
import android.os.Process

private const val SEES_CODES = "android:receive_sensitive_notifications"

internal class OneTimeCodes(private val context: Context) {
  val canBeHidden = Build.VERSION.SDK_INT >= Build.VERSION_CODES.VANILLA_ICE_CREAM

  val areHidden: Boolean
    get() = canBeHidden && !isAllowed()

  private fun isAllowed(): Boolean = try {
    val answers = context.getSystemService(AppOpsManager::class.java)
    val mode = answers?.checkOpNoThrow(SEES_CODES, Process.myUid(), context.packageName)
    mode == null || mode == AppOpsManager.MODE_ALLOWED
  } catch (_: IllegalArgumentException) {
    true
  }
}
