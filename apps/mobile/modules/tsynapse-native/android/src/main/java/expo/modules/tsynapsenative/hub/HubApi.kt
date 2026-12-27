package expo.modules.tsynapsenative.hub

import android.util.Base64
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
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okio.Buffer
import okio.GzipSink
import okio.buffer
import org.json.JSONException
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
  private val patientClient = client.newBuilder()
    .callTimeout(limitMillis * 3, TimeUnit.MILLISECONDS)
    .readTimeout(limitMillis * 3, TimeUnit.MILLISECONDS)
    .build()

  suspend fun me(hubUrl: String): HubAnswer = send(hubUrl, listOf("me")) { get() }

  suspend fun reportBattery(hubUrl: String, deviceId: String, battery: Battery): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "battery")) { put(json(battery.toJson())) }

  suspend fun reportUse(hubUrl: String, deviceId: String, inUse: Boolean, holdsSeconds: Int): HubAnswer {
    val body = JSONObject().put("inUse", inUse).put("seconds", holdsSeconds).put("phonesRing", true)
    return send(hubUrl, listOf("devices", deviceId, "activity")) { put(json(body.toString())) }
  }

  suspend fun reportFacts(hubUrl: String, deviceId: String, facts: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "facts")) { put(json(facts)) }

  suspend fun reportNeighbours(hubUrl: String, deviceId: String, neighbours: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "neighbours")) { put(json(neighbours)) }

  suspend fun mirror(hubUrl: String, deviceId: String, notification: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "notifications")) { post(json(notification)) }

  suspend fun mirrorBatch(hubUrl: String, deviceId: String, batch: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "notifications", "batch"), patientClient) {
      header("Content-Encoding", "gzip").post(zipped(batch))
    }

  suspend fun tellRemoved(hubUrl: String, deviceId: String, removals: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "notification-removals")) { post(json(removals)) }

  suspend fun tellRead(hubUrl: String, deviceId: String, messages: String): HubAnswer =
    send(hubUrl, listOf("devices", deviceId, "read-messages")) { post(json(messages)) }

  suspend fun tellArrived(hubUrl: String, chatWith: String, messages: String): HubAnswer =
    send(hubUrl, listOf("chats", chatWith, "received")) { put(json(messages)) }

  suspend fun reportDelivery(hubUrl: String, fileId: String, problem: String?): HubAnswer =
    send(hubUrl, listOf("files", fileId, "delivery")) {
      put(json(JSONObject().putOpt("problem", problem).toString()))
    }

  suspend fun savePushToken(
    hubUrl: String,
    deviceId: String,
    token: String,
    accepts: String? = null,
    showsWork: Boolean = false,
    sealKey: ByteArray? = null,
  ): HubAnswer {
    val body = JSONObject().put("token", token).putOpt("accepts", accepts)
    if (showsWork) body.put("showsWork", true)
    if (sealKey != null) body.put("sealKey", Base64.encodeToString(sealKey, Base64.NO_WRAP))
    return send(hubUrl, listOf("devices", deviceId, "push-tokens", "fcm")) { put(json(body.toString())) }
  }

  suspend fun read(
    hubUrl: String,
    path: List<String>,
    query: Map<String, String>,
    whenMissing: JSONObject? = null,
    whenRefused: JSONObject? = null,
  ): JSONObject? {
    val address = address(hubUrl, path, query) ?: return null
    val request = Request.Builder().url(address).tag(RouteTaken::class.java, RouteTaken())
      .inTheLanguageOfTheReader().build()
    return await(client.newCall(request), null) { readObject(it, whenMissing, whenRefused) }
  }

  suspend fun reportRun(hubUrl: String, deviceId: String, run: JSONObject): JSONObject? {
    val address = address(hubUrl, listOf("devices", deviceId, "app-run")) ?: return null
    val request = Request.Builder().url(address).tag(RouteTaken::class.java, RouteTaken()).put(json(run.toString())).build()
    return await(client.newCall(request), null) { answer ->
      if (answer.code in betweenUsAndTheHub) null else readObject(answer, whenMissing = null, whenRefused = null) ?: JSONObject()
    }
  }

  private fun json(text: String) = text.toRequestBody(jsonType)

  private fun zipped(text: String): RequestBody {
    val packed = Buffer()
    GzipSink(packed).buffer().use { it.writeUtf8(text) }
    return packed.readByteString().toRequestBody(jsonType)
  }

  private suspend fun send(
    hubUrl: String,
    path: List<String>,
    client: OkHttpClient = this.client,
    prepare: Request.Builder.() -> Request.Builder,
  ): HubAnswer {
    val address = address(hubUrl, path) ?: return HubAnswer.Unreachable
    val route = RouteTaken()
    val request = Request.Builder().url(address).tag(RouteTaken::class.java, route)
      .inTheLanguageOfTheReader().prepare().build()
    return await(client.newCall(request), HubAnswer.Unreachable) { read(it, route) }
  }

  private fun address(hubUrl: String, path: List<String>, query: Map<String, String> = emptyMap()): HttpUrl? {
    val address = hubUrl.toHttpUrlOrNull()?.newBuilder()?.addPathSegments("api/v1") ?: return null
    path.forEach { address.addPathSegment(it) }
    query.forEach { (name, value) -> address.addQueryParameter(name, value) }
    return address.build()
  }

  private suspend fun <T> await(call: Call, lost: T, read: (Response) -> T): T = suspendCancellableCoroutine { waiting ->
    waiting.invokeOnCancellation { call.cancel() }
    call.enqueue(object : Callback {
      override fun onFailure(call: Call, e: IOException) = waiting.resume(lost)

      override fun onResponse(call: Call, response: Response) = waiting.resume(response.use(read))
    })
  }

  private fun readObject(response: Response, whenMissing: JSONObject?, whenRefused: JSONObject?): JSONObject? = try {
    when {
      response.isSuccessful && typeOf(response) == "application/json" ->
        JSONObject(response.peekBody(LONGEST_LIST).string())

      typeOf(response) != "application/problem+json" -> null

      response.code == 404 -> whenMissing

      response.code == 422 -> whenRefused

      else -> null
    }
  } catch (_: IOException) {
    null
  } catch (_: JSONException) {
    null
  }

  private fun typeOf(response: Response): String? =
    response.body?.contentType()?.let { "${it.type}/${it.subtype}" }

  private fun read(response: Response, route: RouteTaken): HubAnswer {
    val type = typeOf(response)
    return when {
      response.code == 204 -> HubAnswer.Accepted(null, route.onTailnet)
      response.isSuccessful && type == "application/json" -> readBody(response, route)
      response.code >= 400 && type == "application/problem+json" -> HubAnswer.Refused(response.code)
      else -> HubAnswer.Unreachable
    }
  }

  private fun readBody(response: Response, route: RouteTaken): HubAnswer = try {
    val fields = readFields(response.peekBody(LONGEST_ANSWER).charStream())
    HubAnswer.Accepted(
      deviceId = fields["deviceId"]?.ifBlank { null },
      onTailnet = route.onTailnet,
      hubId = fields["hubId"]?.ifBlank { null },
      lastSequence = fields["lastSequence"]?.toLongOrNull(),
    )
  } catch (_: IOException) {
    HubAnswer.Unreachable
  } catch (_: IllegalStateException) {
    HubAnswer.Unreachable
  }

  private fun readFields(answer: Reader): Map<String, String> = JsonReader(answer).use { json ->
    val fields = mutableMapOf<String, String>()
    json.beginObject()
    while (json.hasNext()) {
      val name = json.nextName()
      val isWanted = json.peek() == wantedFields[name]
      if (isWanted) fields[name] = json.nextString() else json.skipValue()
    }
    json.endObject()
    if (json.peek() != JsonToken.END_DOCUMENT) throw IOException("the answer goes on after its end")
    fields
  }

  private companion object {
    const val LONGEST_ANSWER = 64L * 1024
    const val LONGEST_LIST = 4L * 1024 * 1024
    val betweenUsAndTheHub = 502..504
    val jsonType = "application/json".toMediaType()
    val wantedFields =
      mapOf("deviceId" to JsonToken.STRING, "hubId" to JsonToken.STRING, "lastSequence" to JsonToken.NUMBER)
  }
}
