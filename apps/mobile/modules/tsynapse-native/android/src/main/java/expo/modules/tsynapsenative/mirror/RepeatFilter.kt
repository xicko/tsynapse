package expo.modules.tsynapsenative.mirror

private const val REMEMBERED = 100

internal class RepeatFilter {
  private data class Shown(val content: MirroredNotification, val shownTime: Long)

  private val shown = object : LinkedHashMap<String, Shown>(REMEMBERED, 0.75f, true) {
    override fun removeEldestEntry(eldest: Map.Entry<String, Shown>) = size > REMEMBERED
  }

  @Synchronized
  fun isRepeat(key: String, content: MirroredNotification, shownTime: Long): Boolean {
    val current = Shown(content.copy(postedAt = 0), shownTime)
    return shown.put(key, current) == current
  }

  @Synchronized
  fun forget(key: String) {
    shown.remove(key)
  }
}
