package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import expo.modules.tsynapsenative.hub.readObject
import org.json.JSONObject

internal class PairingApi(private val calls: HubCalls, private val deviceId: suspend () -> String?) {
  suspend fun pair(port: Int, code: String): HubReply<String?> {
    val phone = deviceId() ?: return HubReply.Away
    val body = bodyOf(JSONObject().put("port", port).put("code", code))
    val reply = calls.ask(listOf("devices", phone, "adb", "pair"), prepare = { post(body) }) { answer ->
      readObject(answer).getString("nodeId")
    }
    return if (reply is HubReply.Given) HubReply.Given(nameOf(reply.value)) else reply
  }

  private suspend fun nameOf(nodeId: String): String? {
    val reply = calls.ask(listOf("nodes")) { answer ->
      val nodes = readObject(answer).getJSONArray("items")
      List(nodes.length(), nodes::getJSONObject).find { it.getString("id") == nodeId }?.getString("displayName")
    }
    return (reply as? HubReply.Given)?.value
  }
}
