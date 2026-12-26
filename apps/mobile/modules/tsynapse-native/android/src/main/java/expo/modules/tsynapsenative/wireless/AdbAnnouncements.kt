package expo.modules.tsynapsenative.wireless

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.os.Build
import android.provider.Settings
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withTimeoutOrNull
import java.net.InetAddress
import kotlin.coroutines.resume

private const val WIRELESS_DEBUGGING = "adb_wifi_enabled"
private const val TRIES = 4
private const val BETWEEN_TRIES = 500L
private const val LONGEST_ANSWER = 3_000L

internal enum class AdbService(val type: String) {
  CONNECT("_adb-tls-connect._tcp"),
  PAIRING("_adb-tls-pairing._tcp"),
}

internal fun <T, R : Any> Flow<T>.answeredWithin(longestMillis: Long, ask: suspend (T) -> R?): Flow<R> =
  mapNotNull { withTimeoutOrNull(longestMillis) { ask(it) } }

internal class AdbAnnouncements(private val context: Context) {
  private val discovery = context.getSystemService(NsdManager::class.java)

  fun wirelessDebuggingIsOn(): Boolean = try {
    Settings.Global.getInt(context.contentResolver, WIRELESS_DEBUGGING, 0) == 1
  } catch (_: SecurityException) {
    false
  }

  fun follow(service: AdbService): Flow<AnnouncedAdb> = names(service.type).answeredWithin(LONGEST_ANSWER, ::addressOf)

  private suspend fun addressOf(service: NsdServiceInfo): AnnouncedAdb? {
    repeat(TRIES) {
      resolve(service)?.let { return it }
      delay(BETWEEN_TRIES)
    }
    return null
  }

  private fun names(type: String): Flow<NsdServiceInfo> = callbackFlow {
    val listener = object : NsdManager.DiscoveryListener {
      override fun onDiscoveryStarted(serviceType: String) = Unit
      override fun onDiscoveryStopped(serviceType: String) = Unit
      override fun onServiceLost(service: NsdServiceInfo) = Unit
      override fun onStopDiscoveryFailed(serviceType: String, errorCode: Int) = Unit

      override fun onServiceFound(service: NsdServiceInfo) {
        trySend(service)
      }

      override fun onStartDiscoveryFailed(serviceType: String, errorCode: Int) {
        close()
      }
    }
    discovery.discoverServices(type, NsdManager.PROTOCOL_DNS_SD, listener)
    awaitClose { stop(listener) }
  }

  private fun stop(listener: NsdManager.DiscoveryListener) = try {
    discovery.stopServiceDiscovery(listener)
  } catch (_: IllegalArgumentException) {
    Unit
  }

  private suspend fun resolve(service: NsdServiceInfo): AnnouncedAdb? = suspendCancellableCoroutine { waiting ->
    val listener = object : NsdManager.ResolveListener {
      override fun onResolveFailed(service: NsdServiceInfo, errorCode: Int) = waiting.resume(null)

      override fun onServiceResolved(service: NsdServiceInfo) =
        waiting.resume(AnnouncedAdb(addressesOf(service), service.port))
    }
    waiting.invokeOnCancellation { giveUp(listener) }
    discovery.resolveService(service, listener)
  }

  private fun giveUp(listener: NsdManager.ResolveListener) {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.UPSIDE_DOWN_CAKE) return
    try {
      discovery.stopServiceResolution(listener)
    } catch (_: IllegalArgumentException) {
      return
    }
  }

  private fun addressesOf(service: NsdServiceInfo): List<InetAddress> =
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
      service.hostAddresses
    } else {
      listOfNotNull(service.host)
    }
}
