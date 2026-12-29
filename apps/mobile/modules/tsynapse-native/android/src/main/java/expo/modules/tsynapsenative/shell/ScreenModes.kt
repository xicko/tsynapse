package expo.modules.tsynapsenative.shell

private const val KEYPAD = 66
private const val WRAPPING = 7
private const val CURSOR = 25

private val sameModeAs = mapOf(47 to 1049, 1047 to 1049, 9 to 1000, 1002 to 1000, 1003 to 1000, 1016 to 1006)
private val known = setOf(1, WRAPPING, CURSOR, 45, KEYPAD, 1000, 1004, 1006, 1049, 2004)
private val usuallyOn = setOf(WRAPPING, CURSOR)
private val softReset = setOf(1, WRAPPING, CURSOR, 45, KEYPAD, 1004, 2004)
private val change = Regex("\u001b(?:([c=>])|\\[(!)p|\\[\\?([0-9;]+)([hl]))")

internal class ScreenModes {
  private val changed = sortedMapOf<Int, String>(compareByDescending { it })

  fun follow(output: String) = change.findAll(output).forEach { found ->
    val (short, soft, numbers, end) = found.destructured
    when {
      short == "c" -> changed.clear()
      short == "=" -> changed[KEYPAD] = found.value
      short == ">" -> changed.remove(KEYPAD)
      soft.isNotEmpty() -> changed.keys.removeAll(softReset)
      else -> numbers.split(';').mapNotNull(String::toIntOrNull).forEach { set(it, isOn = end == "h") }
    }
  }

  private fun set(number: Int, isOn: Boolean) {
    val mode = sameModeAs[number] ?: number
    when {
      mode !in known -> Unit
      isOn == mode in usuallyOn -> changed.remove(mode)
      else -> changed[mode] = "\u001b[?$number${if (isOn) 'h' else 'l'}"
    }
  }

  override fun toString(): String = changed.values.joinToString("")
}
