package expo.modules.tsynapsenative.failures

import android.app.ActivityManager
import android.app.ApplicationExitInfo
import android.content.Context
import android.os.Build
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.logFailure

@RequiresApi(Build.VERSION_CODES.R)
internal fun pastExits(context: Context): List<ApplicationExitInfo> = try {
  context.getSystemService(ActivityManager::class.java)
    ?.getHistoricalProcessExitReasons(context.packageName, 0, 0)
    ?.filter { it.processName == context.packageName }
    .orEmpty()
} catch (failure: RuntimeException) {
  logFailure("asking why the app ended", failure)
  emptyList()
}
