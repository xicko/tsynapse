package expo.modules.tsynapsenative.hub

import okhttp3.Interceptor
import okhttp3.Response
import java.io.IOException
import java.net.InetAddress

internal class RouteTaken {
  var onTailnet = false
}

internal class TailnetGuard(
  private val tunnel: Tunnel,
  private val hubIsOnTailnet: () -> Boolean,
  private val isTailnetAddress: (InetAddress) -> Boolean = { it.isOnTailnet },
) : Interceptor {
  override fun intercept(chain: Interceptor.Chain): Response {
    val connection = chain.connection()
    val onTailnet = connection?.route()?.socketAddress?.address?.let(isTailnetAddress) == true
    if (hubIsOnTailnet() && !onTailnet) throw IOException("the hub is on the tailnet, but this address is not")
    if (onTailnet && !tunnel.carries(connection?.socket()?.localAddress)) throw IOException("the tailnet is not connected")
    chain.request().tag(RouteTaken::class.java)?.onTailnet = onTailnet
    return chain.proceed(chain.request())
  }
}
