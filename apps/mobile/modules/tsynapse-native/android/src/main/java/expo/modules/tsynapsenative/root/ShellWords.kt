package expo.modules.tsynapsenative.root

internal fun shellCommand(words: List<String>): String = words.joinToString(" ", transform = ::quote)

private fun quote(word: String): String {
  require('\u0000' !in word) { "a word for the shell cannot contain a null character" }
  return "'" + word.replace("'", "'\\''") + "'"
}
