package expo.modules.tsynapsenative.clipboard

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import expo.modules.tsynapsenative.hub.readObject
import expo.modules.tsynapsenative.hub.readTimestamp
import okhttp3.Response
import org.json.JSONObject
import java.util.UUID

private const val HELD = "urn:tsynapse:clip-held"

internal data class Clip(
  val id: String,
  val deviceId: String,
  val text: String,
  val isSensitive: Boolean,
  val ageMillis: Long,
)

internal class ClipApi(private val calls: HubCalls) {
  suspend fun share(text: String, isSensitive: Boolean): HubReply<Unit> = calls.ask(listOf("clips"), prepare = {
    header("Idempotency-Key", UUID.randomUUID().toString())
      .post(bodyOf(JSONObject().put("text", text).put("sensitive", isSensitive)))
  }) {}

  suspend fun latest(): HubReply<Clip> = calls.ask(listOf("clips", "latest"), read = ::readClip)
}

internal val HubReply.Refused.isHeld: Boolean
  get() = kind == HELD

private fun readClip(response: Response): Clip {
  val answer = readObject(response)
  val copiedAt = checkNotNull(readTimestamp(answer.getString("copiedAt")))
  val answeredAt = response.headers.getDate("Date")?.time ?: System.currentTimeMillis()
  return Clip(
    id = answer.getString("id"),
    deviceId = answer.getString("deviceId"),
    text = answer.getString("text"),
    isSensitive = answer.optBoolean("sensitive"),
    ageMillis = answeredAt - copiedAt,
  )
}
