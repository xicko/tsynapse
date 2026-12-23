package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.TailnetGuard
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONObject
import java.io.IOException
import java.net.Proxy
import java.util.concurrent.TimeUnit

internal data class OpenAdb(val port: Int, val wirelessDebugging: Boolean)

internal class AdbPortCall(tailnetGuard: TailnetGuard, limitMillis: Long = 10_000) {
  private val client = OkHttpClient.Builder()
    .callTimeout(limitMillis, TimeUnit.MILLISECONDS)
    .followRedirects(false)
    .proxy(Proxy.NO_PROXY)
    .addNetworkInterceptor(tailnetGuard)
    .build()

  suspend fun report(hubUrl: String, deviceId: String, open: OpenAdb?): HubAnswer {
    val address = address(hubUrl, deviceId) ?: return HubAnswer.Unreachable
    val body = JSONObject()
      .put("port", open?.port ?: 0)
      .put("wirelessDebugging", open?.wirelessDebugging == true)
    val request = Request.Builder().url(address).put(body.toString().toRequestBody(jsonType)).build()
    return withContext(Dispatchers.IO) {
      try {
        client.newCall(request).execute().use(::read)
      } catch (_: IOException) {
        HubAnswer.Unreachable
      }
    }
  }

  private fun address(hubUrl: String, deviceId: String): HttpUrl? = hubUrl.toHttpUrlOrNull()
    ?.newBuilder()
    ?.addPathSegments("api/v1/devices")
    ?.addPathSegment(deviceId)
    ?.addPathSegment("adb-port")
    ?.build()

  private fun read(response: Response): HubAnswer {
    val type = response.body?.contentType()?.let { "${it.type}/${it.subtype}" }
    return when {
      response.code == 204 -> HubAnswer.Accepted(null, onTailnet = false)
      response.code >= 400 && type == "application/problem+json" -> HubAnswer.Refused(response.code)
      else -> HubAnswer.Unreachable
    }
  }

  private companion object {
    val jsonType = "application/json".toMediaType()
  }
}
