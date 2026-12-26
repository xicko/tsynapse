package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import org.json.JSONObject

internal class PairingApi(private val calls: HubCalls, private val deviceId: suspend () -> String?) {
  suspend fun pair(nodeId: String, port: Int, code: String): HubReply<Unit> {
    val phone = deviceId() ?: return HubReply.Away
    val body = bodyOf(JSONObject().put("nodeId", nodeId).put("port", port).put("code", code))
    return calls.ask(listOf("devices", phone, "adb", "pair"), prepare = { post(body) }) {}
  }
}
