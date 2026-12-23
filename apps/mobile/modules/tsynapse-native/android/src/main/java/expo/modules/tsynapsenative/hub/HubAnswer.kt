package expo.modules.tsynapsenative.hub

internal sealed interface HubAnswer {
  data class Accepted(
    val deviceId: String?,
    val onTailnet: Boolean,
    val hubId: String? = null,
    val lastSequence: Long? = null,
  ) : HubAnswer

  data class Refused(val status: Int) : HubAnswer {
    val isFinal: Boolean
      get() = status in 400..499 && status !in mayChange
  }

  data object Unreachable : HubAnswer

  private companion object {
    val mayChange = setOf(401, 403, 404, 405, 408, 421, 425, 429)
  }
}
