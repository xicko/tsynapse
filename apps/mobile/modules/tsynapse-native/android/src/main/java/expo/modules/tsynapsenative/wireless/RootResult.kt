package expo.modules.tsynapsenative.wireless

internal enum class RootResult(val value: String) {
  DONE("done"),
  REFUSED("refused"),
  NO_ANSWER("no-answer"),
  NO_TAILNET("no-tailnet"),
  UNPROTECTED("unprotected"),
  DEBUGGING_OFF("debugging-off"),
  NOT_LIMITED("not-limited"),
  NOT_LISTENING("not-listening"),
  STILL_OPEN("still-open"),
  NO_MAGISK("no-magisk"),
  WRONG_MODULE("wrong-module"),
  NOT_INSTALLED("not-installed"),
  FAILED("failed");

  companion object {
    fun of(value: String?): RootResult = entries.find { it.value == value } ?: FAILED
  }
}
