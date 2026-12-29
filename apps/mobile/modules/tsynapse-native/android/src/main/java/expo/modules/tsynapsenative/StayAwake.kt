package expo.modules.tsynapsenative

import android.app.Notification
import android.content.pm.ServiceInfo
import android.os.Build
import androidx.work.CoroutineWorker
import androidx.work.ForegroundInfo

internal suspend fun CoroutineWorker.stayAwake(reason: String, id: Int, notification: Notification) {
  val info = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
    ForegroundInfo(id, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
  } else {
    ForegroundInfo(id, notification)
  }
  try {
    setForeground(info)
  } catch (failure: IllegalStateException) {
    logFailure("staying awake for $reason", failure)
  }
}
