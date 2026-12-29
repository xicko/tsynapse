package expo.modules.tsynapsenative.explorer

private const val MOST_BYTES = 4096
private const val MARK = "‛"
private const val MARK_ITSELF = MARK + MARK

internal fun nameToShow(name: String): String = name.replace(MARK, MARK_ITSELF)

internal fun namesOnDisk(path: String): List<String> {
  if (path.isEmpty()) return emptyList()
  if (path.toByteArray().size > MOST_BYTES) throw badName("The path is too long.")
  return path.split('/').map(::nameOnDisk)
}

internal fun nameOnDisk(part: String): String {
  if (part.isEmpty() || part == "." || part == ".." || '/' in part || '\u0000' in part) throw badName("A name in the path is not allowed.")
  if (MARK in part.replace(MARK_ITSELF, "")) throw badName("$MARK stands alone in a name.")
  return part.replace(MARK_ITSELF, MARK)
}

private fun badName(reason: String) = ExplorerException(Trouble.BAD_NAME, reason)
