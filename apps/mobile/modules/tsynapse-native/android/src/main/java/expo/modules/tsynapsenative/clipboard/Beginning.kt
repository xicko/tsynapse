package expo.modules.tsynapsenative.clipboard

import expo.modules.tsynapsenative.bubble.revealHidden

private const val LOOKED_AT = 4_000
private const val SHOWN = 240
private val spaces = Regex("[ \\t]+")
private val lineEnds = Regex(" ?[\\r\\n][\\s]*")

internal fun beginningOf(text: String): String {
  val lines = text.take(LOOKED_AT).replace(spaces, " ").replace(lineEnds, " ↵ ")
  val shown = revealHidden(lines).trim()
  val isWhole = text.length <= LOOKED_AT && shown.length <= SHOWN
  return if (isWhole) shown else shown.take(SHOWN).trimEnd() + "…"
}
