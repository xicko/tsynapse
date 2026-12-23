package expo.modules.tsynapsenative.transfers

private const val WINDOW = 6_000L
private const val SHORTEST = 1_000L
private const val BETWEEN_SAMPLES = 250L

internal class Speedometer(private val uptime: () -> Long) {
  private data class Sample(val at: Long, val bytes: Long)

  private val samples = ArrayDeque<Sample>()

  @Synchronized
  fun reached(bytes: Long) {
    val now = uptime()
    val last = samples.lastOrNull()
    if (last != null && bytes < last.bytes) samples.clear()
    if (last != null && bytes >= last.bytes && now - last.at < BETWEEN_SAMPLES) return
    samples += Sample(now, bytes)
    while (samples.size > 2 && now - samples[1].at > WINDOW) samples.removeFirst()
  }

  @Synchronized
  fun bytesPerSecond(): Long? {
    val first = samples.firstOrNull() ?: return null
    val last = samples.last()
    val took = uptime() - first.at
    if (took < SHORTEST || last.bytes == first.bytes) return null
    return (last.bytes - first.bytes) * 1_000 / took
  }
}
