package expo.modules.tsynapsenative.hub

internal sealed interface HubReply<out T> {
  data class Given<T>(val value: T) : HubReply<T>

  data class Refused(val status: Int, val detail: String?, val kind: String? = null) : HubReply<Nothing> {
    val isMissing: Boolean
      get() = status == NOT_FOUND

    val cameTooLate: Boolean
      get() = status == CONFLICT || isMissing
  }

  data object Away : HubReply<Nothing>

  private companion object {
    const val NOT_FOUND = 404
    const val CONFLICT = 409
  }
}
