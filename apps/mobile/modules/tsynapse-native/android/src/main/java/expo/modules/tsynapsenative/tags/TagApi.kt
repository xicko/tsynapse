package expo.modules.tsynapsenative.tags

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.bodyOf
import expo.modules.tsynapsenative.hub.readObject
import org.json.JSONObject

private const val DONE = "done"
private const val LOCKED = "locked"
private const val UNKNOWN_TAG = "urn:tsynapse:unknown-tag"

internal data class Tap(val state: String, val message: String) {
  val isDone: Boolean
    get() = state == DONE

  val needsOwner: Boolean
    get() = state == LOCKED
}

internal class TagApi(private val calls: HubCalls) {
  suspend fun tap(code: String, isLocked: Boolean): HubReply<Tap> =
    calls.ask(listOf("tag-taps"), prepare = {
      post(bodyOf(JSONObject().put("code", code).put("locked", isLocked)))
    }) {
      val answer = readObject(it)
      Tap(answer.getString("state"), answer.getString("message"))
    }
}

internal val HubReply.Refused.isFromHubWithoutTags: Boolean
  get() = isMissing && kind != UNKNOWN_TAG
