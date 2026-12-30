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
import kotlinx.coroutines.flow.filterNot
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private const val LONGEST = 170_000L

internal class PairingService : Service() {
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
  private lateinit var notice: PairingNotice
  private var work: Job? = null
  private var pairing: Pairing? = null

  override fun onBind(intent: Intent?): IBinder? = null

  override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
    when (intent?.action) {
      START -> begin(intent)
      TYPED -> typed(intent)
      else -> if (pairing?.isSending != true) stopSelf()
    }
    return START_NOT_STICKY
  }

  private fun begin(intent: Intent) {
    if (pairing?.isSending == true) notice.tellTheEnd(PairingEnd.UNKNOWN)
    work?.cancel()
    pairing = null
    notice = PairingNotice(this, intent.getStringExtra(NAME).orEmpty(), intent.getBooleanExtra(LACKS_OPTIONS, false))
    startInFront()
    val nodeId = intent.getStringExtra(NODE_ID) ?: return stopSelf()
    work = scope.launch {
      val services = withContext(Dispatchers.IO) { Services.of(this@PairingService) }
      val end = pair(services.newPairing(nodeId))
      notice.tellTheEnd(end)
      ServiceCompat.stopForeground(this@PairingService, ServiceCompat.STOP_FOREGROUND_REMOVE)
      if (end != PairingEnd.NOBODY) services.reportAdbNow()
      stopSelf()
    }
  }

  private suspend fun pair(current: Pairing): PairingEnd = coroutineScope {
    pairing = current
    val looking = launch { current.look() }
    val telling = launch { current.step.filterNot { it is PairingStep.Paired }.collect(notice::change) }
    current.untilItEnds(LONGEST).also {
      looking.cancel()
      telling.cancel()
    }
  }

  private fun typed(intent: Intent) {
    val running = work ?: return stopSelf()
    val code = typedCode(intent) ?: return
    pairing?.let { scope.launch(running) { it.send(code) } }
  }

  private fun startInFront() {
    val type = when {
      Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE -> ServiceInfo.FOREGROUND_SERVICE_TYPE_SHORT_SERVICE
      else -> 0
    }
    ServiceCompat.startForeground(this, RUNNING_PAIRING, notice.of(PairingStep.Looking), type)
  }

  override fun onTimeout(startId: Int) {
    notice.tellTheEnd(pairing?.end ?: PairingEnd.NOBODY)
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

    private const val NODE_ID = "nodeId"
    private const val NAME = "name"
    private const val LACKS_OPTIONS = "lacksDeveloperOptions"

    fun start(context: Context, nodeId: String, name: String, lacksDeveloperOptions: Boolean) {
      val intent = Intent(context, PairingService::class.java)
        .setAction(START)
        .putExtra(NODE_ID, nodeId)
        .putExtra(NAME, name)
        .putExtra(LACKS_OPTIONS, lacksDeveloperOptions)
      ContextCompat.startForegroundService(context, intent)
    }
  }
}
