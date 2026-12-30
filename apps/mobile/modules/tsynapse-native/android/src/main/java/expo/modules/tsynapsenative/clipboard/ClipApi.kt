package expo.modules.tsynapsenative.clipboard

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import expo.modules.tsynapsenative.hub.readObject
import expo.modules.tsynapsenative.hub.readTimestamp
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import org.json.JSONObject
import java.io.InputStream
import java.util.UUID

private const val HELD = "urn:tsynapse:clip-held"
private const val OFF = "urn:tsynapse:clipboard-off"
private const val TIME_FOR_A_PICTURE = 60_000L

internal const val LARGEST_PICTURE = 10L shl 20

private val binaryType = "application/octet-stream".toMediaType()

internal data class ClipPicture(val mediaType: String, val sizeBytes: Long)

internal data class Clip(
  val id: String,
  val deviceId: String,
  val text: String,
  val picture: ClipPicture?,
  val isSensitive: Boolean,
  val ageMillis: Long,
)

internal class ClipApi(private val calls: HubCalls) {
  suspend fun share(text: String, isSensitive: Boolean): HubReply<Unit> = calls.ask(listOf("clips"), prepare = {
    header("Idempotency-Key", UUID.randomUUID().toString())
      .post(bodyOf(JSONObject().put("text", text).put("sensitive", isSensitive)))
  }) {}

  suspend fun sharePicture(content: ByteArray): HubReply<Unit> =
    calls.within(TIME_FOR_A_PICTURE).ask(listOf("clips", "pictures"), prepare = {
      header("Idempotency-Key", UUID.randomUUID().toString()).post(content.toRequestBody(binaryType))
    }) {}

  suspend fun latest(): HubReply<Clip> = calls.ask(listOf("clips", "latest"), mapOf("pictures" to "true"), read = ::readClip)

  suspend fun picture(id: String, picture: ClipPicture, read: (InputStream) -> Unit): HubReply<Unit> =
    calls.within(TIME_FOR_A_PICTURE).ask(listOf("clips", id, "picture"), wanted = picture.mediaType) { response ->
      val content = checkNotNull(response.body)
      check(content.contentLength() == picture.sizeBytes)
      read(content.byteStream())
    }
}

internal val HubReply.Refused.isHeld: Boolean
  get() = kind == HELD

internal val HubReply.Refused.isOff: Boolean
  get() = kind == OFF

private fun readClip(response: Response): Clip {
  val answer = readObject(response)
  val copiedAt = checkNotNull(readTimestamp(answer.getString("copiedAt")))
  val answeredAt = response.headers.getDate("Date")?.time ?: System.currentTimeMillis()
  return Clip(
    id = answer.getString("id"),
    deviceId = answer.getString("deviceId"),
    text = answer.getString("text"),
    picture = answer.optJSONObject("picture")?.let { ClipPicture(it.getString("mediaType"), it.getLong("sizeBytes")) },
    isSensitive = answer.optBoolean("sensitive"),
    ageMillis = answeredAt - copiedAt,
  )
}
