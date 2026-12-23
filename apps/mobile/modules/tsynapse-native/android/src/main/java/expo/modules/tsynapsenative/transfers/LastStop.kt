package expo.modules.tsynapsenative.transfers

import android.app.ActivityManager
import android.app.ApplicationExitInfo
import android.content.Context
import android.os.Build
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.ServiceSettings

private const val STOPPED_IN_TASK_MANAGER = "fully stop"

internal class LastStop(private val context: Context, private val settings: ServiceSettings) {
  fun whenNew(act: () -> Unit) {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return
    val stoppedAt = findStop() ?: return
    if (stoppedAt == settings.lastStop) return
    act()
    settings.lastStop = stoppedAt
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun findStop(): Long? = try {
    context.getSystemService(ActivityManager::class.java)
      ?.getHistoricalProcessExitReasons(context.packageName, 0, 0)
      ?.firstOrNull { it.processName == context.packageName }
      ?.takeIf { it.isStop }
      ?.timestamp
  } catch (failure: RuntimeException) {
    logFailure("asking why the app ended", failure)
    null
  }

  private val ApplicationExitInfo.isStop: Boolean
    @RequiresApi(Build.VERSION_CODES.R)
    get() = reason == ApplicationExitInfo.REASON_USER_REQUESTED &&
      description.orEmpty().startsWith(STOPPED_IN_TASK_MANAGER)
}
