package expo.modules.tsynapsenative.mirror

private val codeWords = Regex("""(?i)code|otp|passcode|password|verif|kod|nuuts|код|нууц|баталгаа|(?<!\p{L})pin(?!\p{L})""")
private val codeLike = Regex("""\d{4}|\d{3}[ -]\d{3}|\d( \d){3}|(?=[A-Z]*\d)[A-Z\d]{4}""")

internal val SeenNotification.mayHoldCode: Boolean
  get() = when (reading) {
    is NotificationReading.Whole -> mayHoldCode(reading.content)
    is NotificationReading.Chat -> reading.messages.lastOrNull()?.let { mayHoldCode(it.content) } == true
  }

private fun mayHoldCode(content: MirroredNotification) = mayHoldCode("${content.title}\n${content.body}")

internal fun mayHoldCode(text: String): Boolean = codeWords.containsMatchIn(text) && codeLike.containsMatchIn(text)
