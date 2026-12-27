package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import expo.modules.tsynapsenative.hub.readObject
import expo.modules.tsynapsenative.hub.text
import org.json.JSONObject

private const val ANSWERS = "notification-answers"

internal class WaitingAnswer(
  val id: String,
  val shownAs: String,
  val title: String,
  val conversation: String,
  val text: String?,
  val button: String?,
)

internal enum class AnswerOutcome(val value: String) {
  DONE("done"),
  GONE("gone"),
  CHANGED("changed"),
  OFF("off"),
  FAILED("failed"),
}

internal class AnswerApi(private val calls: HubCalls) {
  suspend fun take(deviceId: String): HubReply<List<WaitingAnswer>> =
    calls.ask(listOf("devices", deviceId, ANSWERS), prepare = { post(bodyOf(JSONObject())) }) { response ->
      val items = readObject(response).getJSONArray("items")
      List(items.length()) { readAnswer(items.getJSONObject(it)) }
    }

  suspend fun settle(deviceId: String, answerId: String, outcome: AnswerOutcome): HubReply<Unit> =
    calls.ask(listOf("devices", deviceId, ANSWERS, answerId), prepare = {
      put(bodyOf(JSONObject().put("outcome", outcome.value)))
    }) {}
}

private fun readAnswer(json: JSONObject) = WaitingAnswer(
  id = json.getString("id"),
  shownAs = json.getString("shownAs"),
  title = json.optString("title"),
  conversation = json.optString("conversation"),
  text = json.text("text"),
  button = json.text("button"),
)
