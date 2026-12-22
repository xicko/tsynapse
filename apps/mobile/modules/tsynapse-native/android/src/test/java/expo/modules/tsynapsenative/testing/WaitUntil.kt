package expo.modules.tsynapsenative.testing

private const val PATIENCE = 5_000L

internal fun waitUntil(description: String, isTrue: () -> Boolean) {
  val end = System.currentTimeMillis() + PATIENCE
  while (!isTrue()) {
    check(System.currentTimeMillis() < end) { "waited too long until $description" }
    Thread.sleep(10)
  }
}
