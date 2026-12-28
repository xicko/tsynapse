package expo.modules.tsynapsenative.transfers

import android.content.res.Resources
import expo.modules.tsynapsenative.R
import java.math.BigDecimal
import java.math.RoundingMode

private const val UNIT = 1024.0
private const val MINUTE = 60L
private const val HOUR = 60 * MINUTE
private const val DAY = 24 * HOUR

private val sizeUnits = listOf("B", "KB", "MB", "GB", "TB")

internal class Progress(pictured: List<ShownTransfer>, beyond: Long = 0) {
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

internal fun Resources.span(seconds: Long): String {
  val days = (seconds / DAY).toInt()
  return when {
    seconds < MINUTE -> getString(R.string.tsynapse_span_short)
    seconds < HOUR -> getString(R.string.tsynapse_span_minutes, seconds / MINUTE)
    seconds < DAY -> getString(R.string.tsynapse_span_hours, seconds / HOUR)
    else -> getQuantityString(R.plurals.tsynapse_span_days, days, days)
  }
}
