package expo.modules.tsynapsenative.hub

import android.os.SystemClock
import okhttp3.ConnectionPool
import okhttp3.Interceptor
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okio.BufferedSink
import java.net.Proxy

private const val SURELY_OPEN = 10_000L
private val onlyRead = setOf("GET", "HEAD")

internal fun clientOfHub(tailnetGuard: TailnetGuard): OkHttpClient.Builder = OkHttpClient.Builder()
  .followRedirects(false)
  .proxy(Proxy.NO_PROXY)
  .sendChangesOnce()
  .addNetworkInterceptor(tailnetGuard)

internal fun OkHttpClient.Builder.sendChangesOnce(): OkHttpClient.Builder {
  val connections = ConnectionPool()
  return connectionPool(connections).addInterceptor(ChangesSentOnce(connections))
}

private class ChangesSentOnce(private val connections: ConnectionPool) : Interceptor {
  @Volatile
  private var answeredAt = 0L

  override fun intercept(chain: Interceptor.Chain): Response {
    val request = chain.request()
    val mayArriveTwice = request.method in onlyRead || request.header("Idempotency-Key") != null
    if (!mayArriveTwice && SystemClock.elapsedRealtime() - answeredAt > SURELY_OPEN) connections.evictAll()
    return chain.proceed(if (mayArriveTwice) request else request.once())
      .also { answeredAt = SystemClock.elapsedRealtime() }
  }

  private fun Request.once() = newBuilder().method(method, SentOnce(body ?: ByteArray(0).toRequestBody())).build()
}

private class SentOnce(private val body: RequestBody) : RequestBody() {
  override fun contentType() = body.contentType()

  override fun contentLength() = body.contentLength()

  override fun isOneShot() = true

  override fun writeTo(sink: BufferedSink) = body.writeTo(sink)
}
