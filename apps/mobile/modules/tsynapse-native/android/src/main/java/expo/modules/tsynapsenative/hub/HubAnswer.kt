package expo.modules.tsynapsenative.hub

internal sealed interface HubAnswer {
  data class Accepted(
    val deviceId: String?,
    val onTailnet: Boolean,
    val lastSequence: Long? = null,
    val state: String? = null,
  ) : HubAnswer

  data class Refused(val status: Int) : HubAnswer {
    val isFinal: Boolean
      get() = status in 400..499 && status !in mayChange

    val isAboutThisDevice: Boolean
      get() = status == 401 || status == 403
  }

  data object Unreachable : HubAnswer

  private companion object {
    val mayChange = setOf(401, 403, 404, 405, 408, 421, 425, 429)
  }
}
