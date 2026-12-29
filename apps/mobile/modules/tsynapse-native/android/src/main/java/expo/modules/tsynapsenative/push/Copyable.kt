package expo.modules.tsynapsenative.push

private const val CUT_OFF = "…"

internal data class Copyable(val text: String, val isCode: Boolean)

internal val PushedMessage.copyable: Copyable?
  get() = when (data["category"]) {
    "note" -> body?.takeIf { it.isNotBlank() && !it.endsWith(CUT_OFF) }?.let { Copyable(it, isCode = false) }
    "notification" -> data["code"]?.let { Copyable(it, isCode = true) }
    else -> null
  }
