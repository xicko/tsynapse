package expo.modules.tsynapsenative.hub

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.Proxy
import java.util.concurrent.TimeUnit

private const val LONGEST_ANSWER = 1024L * 1024
private const val LONGEST_PROBLEM = 64L * 1024
private const val LONGEST_DETAIL = 300

private const val JSON = "application/json"

private val withoutText = setOf(202, 204)
private val jsonType = JSON.toMediaType()

internal class HubCalls private constructor(private val client: OkHttpClient, private val hubUrl: () -> String?) {
  constructor(tailnetGuard: TailnetGuard, hubUrl: () -> String?, limitMillis: Long) : this(
    OkHttpClient.Builder()
      .callTimeout(limitMillis, TimeUnit.MILLISECONDS)
      .readTimeout(limitMillis, TimeUnit.MILLISECONDS)
      .followRedirects(false)
      .proxy(Proxy.NO_PROXY)
      .addNetworkInterceptor(tailnetGuard)
      .build(),
    hubUrl,
  )

  fun within(limitMillis: Long) = HubCalls(
    client.newBuilder()
      .callTimeout(limitMillis, TimeUnit.MILLISECONDS)
      .readTimeout(limitMillis, TimeUnit.MILLISECONDS)
      .build(),
    hubUrl,
  )

  suspend fun <T> ask(
    path: List<String>,
    query: Map<String, String> = emptyMap(),
    prepare: Request.Builder.() -> Request.Builder = { get() },
    wanted: String = JSON,
    read: (Response) -> T,
  ): HubReply<T> {
    val address = address(path, query) ?: return HubReply.Away
    return try {
      val request = Request.Builder().url(address).inTheLanguageOfTheReader().prepare().build()
      client.newCall(request).answerWith { response ->
        when {
          response.isSuccessful && (response.code in withoutText || typeOf(response) == wanted) ->
            HubReply.Given(understand(response, read))

          response.code >= 400 && typeOf(response) == "application/problem+json" -> refusal(response)

          else -> HubReply.Away
        }
      }
    } catch (_: IOException) {
      HubReply.Away
    }
  }

  private fun <T> understand(response: Response, read: (Response) -> T): T = try {
    read(response)
  } catch (failure: JSONException) {
    throw IOException("the answer is not from a hub", failure)
  } catch (failure: IllegalStateException) {
    throw IOException("the answer has another shape", failure)
  }

  private fun address(path: List<String>, query: Map<String, String>): HttpUrl? {
    val address = hubUrl()?.toHttpUrlOrNull()?.newBuilder()?.addPathSegments("api/v1") ?: return null
    path.forEach { address.addPathSegment(it) }
    query.forEach { (name, value) -> address.addQueryParameter(name, value) }
    return address.build()
  }

  private fun typeOf(response: Response): String? = response.body?.contentType()?.let { "${it.type}/${it.subtype}" }

  private fun refusal(response: Response): HubReply.Refused {
    val problem = runCatching { JSONObject(response.peekBody(LONGEST_PROBLEM).string()) }.getOrDefault(JSONObject())
    val detail = problem.optString("detail").ifBlank { problem.optString("title") }
    return HubReply.Refused(response.code, detail.take(LONGEST_DETAIL).ifBlank { null }, problem.text("type"))
  }
}

internal fun bodyOf(json: JSONObject): RequestBody = json.toString().toRequestBody(jsonType)

internal fun readObject(response: Response) = JSONObject(response.peekBody(LONGEST_ANSWER).string())

internal fun JSONObject.text(name: String): String? = if (has(name) && !isNull(name)) getString(name) else null
