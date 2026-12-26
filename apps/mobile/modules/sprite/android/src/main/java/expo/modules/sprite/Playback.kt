package expo.modules.sprite

internal class Playback(
  private val cells: List<Int>,
  private val beat: Long,
  private val offset: Long,
) {
  val still: Int = cells.firstOrNull() ?: 0

  fun cellAt(now: Long): Int = if (cells.isEmpty()) still else cellOf(now / beat)

  fun untilChange(now: Long): Long? {
    if (cells.isEmpty()) return null
    val beats = now / beat
    val shown = cellOf(beats)
    val ahead = (1 until cells.size).firstOrNull { cellOf(beats + it) != shown } ?: return null
    return (beats + ahead) * beat - now
  }

  private fun cellOf(beats: Long): Int = cells[Math.floorMod(beats + offset, cells.size)]
}
