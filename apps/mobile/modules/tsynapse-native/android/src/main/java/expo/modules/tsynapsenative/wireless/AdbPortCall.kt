package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.PROBLEM
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.hub.addressOnHub
import expo.modules.tsynapsenative.hub.mediaType
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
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
    val address = addressOnHub(hubUrl, listOf("devices", deviceId, "adb-port")) ?: return HubAnswer.Unreachable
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

  private fun read(response: Response): HubAnswer = when {
    response.code == 204 -> HubAnswer.Accepted(null, onTailnet = false)
    response.code >= 400 && response.mediaType == PROBLEM -> HubAnswer.Refused(response.code)
    else -> HubAnswer.Unreachable
  }

  private companion object {
    val jsonType = "application/json".toMediaType()
  }
}
