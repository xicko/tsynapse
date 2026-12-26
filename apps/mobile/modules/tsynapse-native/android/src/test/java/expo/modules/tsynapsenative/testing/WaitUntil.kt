package expo.modules.tsynapsenative.testing

private const val PATIENCE = 30L

internal fun waitUntil(description: String, seconds: Long = PATIENCE, isTrue: () -> Boolean) {
  val end = System.currentTimeMillis() + seconds * 1_000
  while (!isTrue()) {
    check(System.currentTimeMillis() < end) { "waited too long until $description" }
    Thread.sleep(10)
  }
}
