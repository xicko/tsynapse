package expo.modules.tsynapsenative.wireless

import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.withTimeoutOrNull
import java.net.InetAddress
import java.net.NetworkInterface

internal data class AnnouncedAdb(val addresses: List<InetAddress>, val port: Int)

internal class WirelessDebugging(
  private val mayBeOn: () -> Boolean,
  private val announced: Flow<AnnouncedAdb>,
  private val ownAddresses: () -> Set<InetAddress> = ::addressesOfThisPhone,
  private val accessOf: (Int) -> PortAccess = { PortAccess.of(it) },
  private val patienceMillis: Long = 4_000,
) {
  suspend fun port(): Int? {
    if (!mayBeOn()) return null
    val ports = mutableSetOf<Int>()
    withTimeoutOrNull(patienceMillis) {
      announced.collect { adb -> if (adb.addresses.any { it in ownAddresses() }) ports += adb.port }
    }
    return ports.singleOrNull()?.takeIf { accessOf(it) != PortAccess.CLOSED }
  }
}

internal fun addressesOfThisPhone(): Set<InetAddress> =
  runCatching { NetworkInterface.getNetworkInterfaces().toList().flatMap { it.inetAddresses.toList() }.toSet() }
    .getOrDefault(emptySet())
