package expo.modules.tsynapsenative.shell

import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.push.postNotice
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

internal const val SHELLS_OPEN = 7_202

internal class ShellService : Service() {
  private val scope = CoroutineScope(Job() + Dispatchers.Main.immediate)
  private var watching: Job? = null
  private var lastStart = 0

  override fun onBind(intent: Intent?): IBinder? = null

  override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
    lastStart = startId
    val shells = Services.of(this).shells
    startInFront(shells.open.value.size)
    if (intent?.action == CLOSE_ALL) shells.closeAll()
    if (watching == null) watching = scope.launch { follow(shells) }
    if (!shells.isAnyOpen) stopSelf(startId)
    return START_NOT_STICKY
  }

  private suspend fun follow(shells: Shells) =
    shells.open.map { it.size }.distinctUntilChanged().collect { count ->
      if (count == 0) stopSelf(lastStart) else postNotice(this, null, SHELLS_OPEN) { shellNotice(this, count) }
    }

  private fun startInFront(count: Int) {
    val type = when {
      Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE -> ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE
      else -> 0
    }
    ServiceCompat.startForeground(this, SHELLS_OPEN, shellNotice(this, count.coerceAtLeast(1)), type)
  }

  override fun onDestroy() {
    scope.cancel()
    super.onDestroy()
  }

  companion object {
    const val CLOSE_ALL = "tsynapse.shell.close-all"

    fun start(context: Context) =
      ContextCompat.startForegroundService(context, Intent(context, ShellService::class.java))
  }
}
