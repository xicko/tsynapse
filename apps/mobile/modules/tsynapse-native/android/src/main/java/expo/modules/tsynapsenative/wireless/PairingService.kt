package expo.modules.tsynapsenative.wireless

import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.onEach
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

private const val ID = 7_201
private const val LONGEST = 170_000L

internal class PairingService : Service() {
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
  private val notice by lazy { PairingNotice(this) }
  private var work: Job? = null
  private var pairing: Pairing? = null

  override fun onBind(intent: Intent?): IBinder? = null

  override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
    when (intent?.action) {
      START -> begin()
      TYPED -> typed(intent)
      else -> stopSelf()
    }
    return START_NOT_STICKY
  }

  private fun begin() {
    show(PairingStep.Looking)
    work?.cancel()
    work = scope.launch {
      val services = withContext(Dispatchers.IO) { Services.of(this@PairingService) }
      val paired = withTimeoutOrNull(LONGEST) { pair(services.newPairing()) }
      if (paired == null) notice.tellThatTimeIsOver() else notice.tell(paired)
      ServiceCompat.stopForeground(this@PairingService, ServiceCompat.STOP_FOREGROUND_REMOVE)
      if (paired != null) services.reportAdbNow()
      stopSelf()
    }
  }

  private suspend fun pair(pairing: Pairing): PairingStep.Paired = coroutineScope {
    this@PairingService.pairing = pairing
    val looking = launch { pairing.look() }
    pairing.step
      .onEach { if (it !is PairingStep.Paired) show(it) }
      .filterIsInstance<PairingStep.Paired>()
      .first()
      .also { looking.cancel() }
  }

  private fun typed(intent: Intent) {
    val current = pairing ?: return stopSelf()
    typedCode(intent)?.let { scope.launch { current.send(it) } }
  }

  private fun show(step: PairingStep) {
    val type = when {
      Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE -> ServiceInfo.FOREGROUND_SERVICE_TYPE_SHORT_SERVICE
      else -> 0
    }
    ServiceCompat.startForeground(this, ID, notice.of(step), type)
  }

  override fun onTimeout(startId: Int) {
    notice.tellThatTimeIsOver()
    stopSelf()
  }

  override fun onDestroy() {
    scope.cancel()
    super.onDestroy()
  }

  companion object {
    const val START = "tsynapse.pairing.start"
    const val TYPED = "tsynapse.pairing.typed"
    const val STOP = "tsynapse.pairing.stop"

    fun start(context: Context) =
      ContextCompat.startForegroundService(context, Intent(context, PairingService::class.java).setAction(START))
  }
}
