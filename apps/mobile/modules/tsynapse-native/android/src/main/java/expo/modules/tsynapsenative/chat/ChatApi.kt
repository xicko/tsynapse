package expo.modules.tsynapsenative.chat

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import org.json.JSONObject

internal class ChatApi(private val calls: HubCalls) {
  suspend fun write(recipientId: String?, text: String, key: String): HubReply<Unit> =
    calls.ask(listOf("notes"), prepare = {
      header("Idempotency-Key", key).post(bodyOf(JSONObject().put("body", text).putOpt("recipientId", recipientId)))
    }) { }
}
