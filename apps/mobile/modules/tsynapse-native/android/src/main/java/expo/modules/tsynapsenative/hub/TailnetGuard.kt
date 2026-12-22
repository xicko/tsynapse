package expo.modules.tsynapsenative.hub

import okhttp3.Interceptor
import okhttp3.Response
import java.io.IOException

internal class RouteTaken {
  var onTailnet = false
}

internal class TailnetGuard(
  private val tunnel: Tunnel,
  private val hubIsOnTailnet: () -> Boolean,
) : Interceptor {
  override fun intercept(chain: Interceptor.Chain): Response {
    val onTailnet = chain.connection()?.route()?.socketAddress?.address?.isOnTailnet == true
    if ((onTailnet || hubIsOnTailnet()) && !tunnel.isUp()) throw IOException("the tailnet is not connected")
    chain.request().tag(RouteTaken::class.java)?.onTailnet = onTailnet
    return chain.proceed(chain.request())
  }
}
