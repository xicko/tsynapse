package expo.modules.tsynapsenative.transfers

private const val LONGEST_NAME = 200
private const val LONGEST_EXTENSION = 20
private const val FORBIDDEN = "/\\:*?\"<>|%#"

internal fun safeFileName(name: String): String {
  val plain = name.map { if (it < ' ' || it == '\u007f' || it in FORBIDDEN) '_' else it }.joinToString("")
  val trimmed = plain.trim { it == '.' || it.isWhitespace() }
  if (trimmed.isEmpty()) return "file"
  val dot = trimmed.lastIndexOf('.')
  val extension = if (dot > 0) trimmed.substring(dot) else ""
  if (sizeOf(extension) > LONGEST_EXTENSION) return cutTo(trimmed, LONGEST_NAME)
  return cutTo(trimmed.removeSuffix(extension), LONGEST_NAME - sizeOf(extension)) + extension
}

private fun sizeOf(text: String): Int = text.toByteArray().size

private fun cutTo(text: String, limit: Int): String {
  var end = 0
  var size = 0
  while (end < text.length) {
    val next = text.offsetByCodePoints(end, 1)
    size += sizeOf(text.substring(end, next))
    if (size > limit) break
    end = next
  }
  return text.substring(0, end)
}
