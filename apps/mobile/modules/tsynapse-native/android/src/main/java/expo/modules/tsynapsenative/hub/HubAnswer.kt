package expo.modules.tsynapsenative.hub

import org.json.JSONObject

internal sealed interface HubAnswer {
  data class Accepted(val body: JSONObject?, val onTailnet: Boolean) : HubAnswer

  data class Refused(val status: Int) : HubAnswer {
    val isFinal: Boolean
      get() = status in 400..499 && status !in mayChange
  }

  data object Unreachable : HubAnswer

  private companion object {
    val mayChange = setOf(401, 403, 404, 405, 408, 421, 425, 429)
  }
}
