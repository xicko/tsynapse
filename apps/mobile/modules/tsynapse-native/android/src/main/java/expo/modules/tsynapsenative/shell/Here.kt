package expo.modules.tsynapsenative.shell

internal enum class Here(val value: String) {
  APP("app"),
  ROOT("root"),
  ;

  companion object {
    fun of(value: String): Here = entries.first { it.value == value }
  }
}
