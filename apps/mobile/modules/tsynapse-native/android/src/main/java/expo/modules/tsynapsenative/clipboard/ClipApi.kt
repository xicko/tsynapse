package expo.modules.tsynapsenative.clipboard

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import org.json.JSONObject
import java.util.UUID

private const val HELD = "urn:tsynapse:clip-held"

internal class ClipApi(private val calls: HubCalls) {
  suspend fun share(text: String, isSensitive: Boolean): HubReply<Unit> = calls.ask(listOf("clips"), prepare = {
    header("Idempotency-Key", UUID.randomUUID().toString())
      .post(bodyOf(JSONObject().put("text", text).put("sensitive", isSensitive)))
  }) {}
}

internal val HubReply.Refused.isHeld: Boolean
  get() = kind == HELD
