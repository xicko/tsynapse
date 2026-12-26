package expo.modules.tsynapsenative.locked

import android.app.Application
import android.os.Build
import androidx.annotation.RequiresApi
import androidx.core.app.AppComponentFactory

private const val LOCKED_PROCESS = ":locked"

@RequiresApi(Build.VERSION_CODES.P)
internal class LockedProcessFactory : AppComponentFactory() {
  override fun instantiateApplicationCompat(loader: ClassLoader, className: String): Application =
    if (Application.getProcessName().endsWith(LOCKED_PROCESS)) {
      Application()
    } else {
      super.instantiateApplicationCompat(loader, className)
    }
}
