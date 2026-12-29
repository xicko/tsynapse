package expo.modules.tsynapsenative.shell

import java.io.File
import java.io.IOException

private const val DOLLAR = '$'

private val start = """
  [[ -r /system/etc/mkshrc ]] && . /system/etc/mkshrc
  unset ENV
  PS1='$DOLLAR{|
    local e=$DOLLAR? folder=$DOLLAR{PWD##*/}

    (( e )) && REPLY+="${DOLLAR}e|"
    REPLY+=$DOLLAR{folder:-/}

    return ${DOLLAR}e
  } $DOLLAR '

""".trimIndent()

internal fun shortPrompt(directory: File): Map<String, String> {
  val file = File(directory, "shell-start")
  return try {
    if (!file.exists() || file.readText() != start) file.writeText(start)
    mapOf("ENV" to file.path)
  } catch (_: IOException) {
    emptyMap()
  }
}
