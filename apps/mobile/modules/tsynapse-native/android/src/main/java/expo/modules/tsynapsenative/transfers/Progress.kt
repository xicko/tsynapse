package expo.modules.tsynapsenative.transfers

import java.math.BigDecimal
import java.math.RoundingMode

private const val UNIT = 1024.0
private const val MINUTE = 60L
private const val HOUR = 60 * MINUTE
private const val DAY = 24 * HOUR

private val sizeUnits = listOf("B", "KB", "MB", "GB", "TB")

internal class Progress(pictured: List<Pictured>, beyond: Long = 0) {
  private val size = beyond + pictured.sumOf { it.transfer.size }
  private val done =
    beyond + pictured.sumOf { if (it.shown.phase == Phase.MOVING) it.shown.bytes else it.transfer.done }

  val bytesPerSecond: Long? = pictured.mapNotNull { it.shown.bytesPerSecond }.takeIf { it.isNotEmpty() }?.sum()

  val percent: Int = if (size <= 0) 0 else (done * 100 / size).coerceIn(0, 100).toInt()

  val secondsLeft: Long? = bytesPerSecond?.takeIf { it > 0 }?.let { (size - done).coerceAtLeast(0) / it }
}

internal fun formatBytes(bytes: Long): String = sizeText(bytes, mostDigits = 1)

internal fun formatSize(bytes: Long): String = sizeText(bytes, mostDigits = 2)

private fun sizeText(bytes: Long, mostDigits: Int): String {
  var amount = bytes.coerceAtLeast(0).toDouble()
  var unit = 0
  while (amount >= UNIT && unit < sizeUnits.lastIndex) {
    amount /= UNIT
    unit += 1
  }
  val digits = if (amount >= 100 || unit == 0) 0 else mostDigits
  val rounded = BigDecimal(amount).setScale(digits, RoundingMode.HALF_UP).stripTrailingZeros().toPlainString()
  return "$rounded ${sizeUnits[unit]}"
}

internal fun formatSpan(seconds: Long): String = when {
  seconds < MINUTE -> "less than a minute"
  seconds < HOUR -> "${seconds / MINUTE} min"
  seconds < DAY -> "${seconds / HOUR} h"
  seconds < 2 * DAY -> "1 day"
  else -> "${seconds / DAY} days"
}
