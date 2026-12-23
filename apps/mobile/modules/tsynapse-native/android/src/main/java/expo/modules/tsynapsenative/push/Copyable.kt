package expo.modules.tsynapsenative.push

private const val CUT_OFF = "…"
private val codeWords = Regex("""(?i)code|otp|passcode|verif|kod|код|нууц|баталгаа|(?<!\p{L})pin(?!\p{L})""")
private val numbers = Regex("""(?<![\d.,:/+])(?<!\d-)(\d{4,8}|\d{3}[ -]\d{3})(?!\d|[.,:/-]\d)""")

internal data class Copyable(val text: String, val isCode: Boolean)

internal val PushedMessage.copyable: Copyable?
  get() {
    val text = body?.takeIf { it.isNotBlank() && !it.endsWith(CUT_OFF) } ?: return null
    return when (data["category"]) {
      "note" -> Copyable(text, isCode = false)
      "notification" -> codeIn(listOfNotNull(title, text).joinToString("\n"))?.let { Copyable(it, isCode = true) }
      else -> null
    }
  }

internal fun codeIn(text: String): String? {
  if (!codeWords.containsMatchIn(text)) return null
  return numbers.findAll(text).map { found -> found.value.filter(Char::isDigit) }.distinct().singleOrNull()
}
