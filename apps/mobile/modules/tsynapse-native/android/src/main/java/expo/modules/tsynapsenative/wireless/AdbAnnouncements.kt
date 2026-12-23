package expo.modules.tsynapsenative.wireless

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.os.Build
import android.provider.Settings
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.suspendCancellableCoroutine
import java.net.InetAddress
import kotlin.coroutines.resume

private const val WIRELESS_DEBUGGING = "adb_wifi_enabled"
private const val CONNECT_SERVICE = "_adb-tls-connect._tcp"

internal class AdbAnnouncements(private val context: Context) {
  private val discovery = context.getSystemService(NsdManager::class.java)

  fun wirelessDebuggingIsOn(): Boolean = try {
    Settings.Global.getInt(context.contentResolver, WIRELESS_DEBUGGING, 0) == 1
  } catch (_: SecurityException) {
    false
  }

  fun follow(): Flow<AnnouncedAdb> = names().mapNotNull { resolve(it) }

  private fun names(): Flow<NsdServiceInfo> = callbackFlow {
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
    discovery.discoverServices(CONNECT_SERVICE, NsdManager.PROTOCOL_DNS_SD, listener)
    awaitClose { stop(listener) }
  }

  private fun stop(listener: NsdManager.DiscoveryListener) = try {
    discovery.stopServiceDiscovery(listener)
  } catch (_: IllegalArgumentException) {
    Unit
  }

  private suspend fun resolve(service: NsdServiceInfo): AnnouncedAdb? = suspendCancellableCoroutine { waiting ->
    discovery.resolveService(service, object : NsdManager.ResolveListener {
      override fun onResolveFailed(service: NsdServiceInfo, errorCode: Int) = waiting.resume(null)

      override fun onServiceResolved(service: NsdServiceInfo) =
        waiting.resume(AnnouncedAdb(addressesOf(service), service.port))
    })
  }

  private fun addressesOf(service: NsdServiceInfo): List<InetAddress> =
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
      service.hostAddresses
    } else {
      listOfNotNull(service.host)
    }
}
