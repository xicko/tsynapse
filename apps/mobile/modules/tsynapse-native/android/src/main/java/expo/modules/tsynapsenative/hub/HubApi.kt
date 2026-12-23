package expo.modules.tsynapsenative.hub

import android.util.JsonReader
import android.util.JsonToken
import expo.modules.tsynapsenative.battery.Battery
import kotlinx.coroutines.suspendCancellableCoroutine
import okhttp3.Call
import okhttp3.Callback
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONObject
import java.io.IOException
import java.io.Reader
import java.net.Proxy
import java.util.concurrent.TimeUnit
import kotlin.coroutines.resume

internal class HubApi(tailnetGuard: TailnetGuard, limitMillis: Long = 10_000) {
  private val client = OkHttpClient.Builder()
    .callTimeout(limitMillis, TimeUnit.MILLISECONDS)
    .followRedirects(false)
    .proxy(Proxy.NO_PROXY)
    .addNetworkInterceptor(tailnetGuard)
    .build()

  suspend fun me(hubUrl: String): HubAnswer = send(hubUrl, listOf("me")) { get() }

  suspend fun reportBattery(hubUrl: String, deviceId: String, battery: Battery): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "battery")) { put(json(battery.toJson())) }

  suspend fun mirror(hubUrl: String, deviceId: String, notification: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "notifications")) { post(json(notification)) }

  suspend fun savePushToken(hubUrl: String, deviceId: String, token: String, accepts: String? = null): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "push-tokens", "fcm")) {
      put(json(JSONObject().put("token", token).putOpt("accepts", accepts).toString()))
    }

  private fun json(text: String) = text.toRequestBody(jsonType)

  private suspend fun send(
    hubUrl: String,
    path: List<String>,
    prepare: Request.Builder.() -> Request.Builder,
  ): HubAnswer {
    val address = address(hubUrl, path) ?: return HubAnswer.Unreachable
    val route = RouteTaken()
    val request = Request.Builder().url(address).tag(RouteTaken::class.java, route).prepare().build()
    return await(client.newCall(request), route)
  }

  private fun address(hubUrl: String, path: List<String>): HttpUrl? {
    val address = hubUrl.toHttpUrlOrNull()?.newBuilder()?.addPathSegments("api/v1") ?: return null
    path.forEach { address.addPathSegment(it) }
    return address.build()
  }

  private suspend fun await(call: Call, route: RouteTaken): HubAnswer = suspendCancellableCoroutine { waiting ->
    waiting.invokeOnCancellation { call.cancel() }
    call.enqueue(object : Callback {
      override fun onFailure(call: Call, e: IOException) = waiting.resume(HubAnswer.Unreachable)

      override fun onResponse(call: Call, response: Response) =
        waiting.resume(response.use { read(it, route) })
    })
  }

  private fun read(response: Response, route: RouteTaken): HubAnswer {
    val type = response.body?.contentType()?.let { "${it.type}/${it.subtype}" }
    return when {
      response.code == 204 -> HubAnswer.Accepted(null, route.onTailnet)
      response.isSuccessful && type == "application/json" -> readBody(response, route)
      response.code >= 400 && type == "application/problem+json" -> HubAnswer.Refused(response.code)
      else -> HubAnswer.Unreachable
    }
  }

  private fun readBody(response: Response, route: RouteTaken): HubAnswer = try {
    HubAnswer.Accepted(readDeviceId(response.peekBody(LONGEST_ANSWER).charStream()), route.onTailnet)
  } catch (_: IOException) {
    HubAnswer.Unreachable
  } catch (_: IllegalStateException) {
    HubAnswer.Unreachable
  }

  private fun readDeviceId(answer: Reader): String? = JsonReader(answer).use { json ->
    var deviceId: String? = null
    json.beginObject()
    while (json.hasNext()) {
      val isDeviceId = json.nextName() == "deviceId" && json.peek() == JsonToken.STRING
      if (isDeviceId) deviceId = json.nextString() else json.skipValue()
    }
    json.endObject()
    if (json.peek() != JsonToken.END_DOCUMENT) throw IOException("the answer goes on after its end")
    deviceId?.takeIf { it.isNotBlank() }
  }

  private companion object {
    const val LONGEST_ANSWER = 64L * 1024
    val jsonType = "application/json".toMediaType()
  }
}
