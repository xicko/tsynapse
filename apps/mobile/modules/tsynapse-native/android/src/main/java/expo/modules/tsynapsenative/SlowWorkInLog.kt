package expo.modules.tsynapsenative

import android.app.Application
import android.content.pm.ApplicationInfo
import android.os.StrictMode
import expo.modules.core.interfaces.ApplicationLifecycleListener

internal class SlowWorkInLog : ApplicationLifecycleListener {
  override fun onCreate(application: Application) {
    if (application.applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE == 0) return
    StrictMode.setThreadPolicy(
      StrictMode.ThreadPolicy.Builder()
        .detectDiskReads()
        .detectDiskWrites()
        .detectNetwork()
        .penaltyLog()
        .build(),
    )
    StrictMode.setVmPolicy(
      StrictMode.VmPolicy.Builder()
        .detectLeakedClosableObjects()
        .detectLeakedSqlLiteObjects()
        .detectLeakedRegistrationObjects()
        .penaltyLog()
        .build(),
    )
  }
}
