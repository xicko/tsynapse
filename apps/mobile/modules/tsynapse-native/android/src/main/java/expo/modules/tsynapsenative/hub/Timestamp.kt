package expo.modules.tsynapsenative.hub

import java.text.ParseException
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone

private const val WHOLE_SECONDS = "yyyy-MM-dd'T'HH:mm:ss"

private fun inUtc(pattern: String) =
  SimpleDateFormat(pattern, Locale.ROOT).apply { timeZone = TimeZone.getTimeZone("UTC") }

internal fun timestamp(millis: Long): String = inUtc("$WHOLE_SECONDS.SSS'Z'").format(Date(millis))

internal fun readTimestamp(text: String): Long? = try {
  if (text.endsWith("Z")) inUtc(WHOLE_SECONDS).parse(text)?.time else null
} catch (_: ParseException) {
  null
}
