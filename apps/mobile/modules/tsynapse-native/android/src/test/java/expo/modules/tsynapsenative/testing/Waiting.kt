package expo.modules.tsynapsenative.testing

import expo.modules.tsynapsenative.storage.NewNotification
import expo.modules.tsynapsenative.storage.Outbox

internal fun waiting(title: String, app: String = CHAT, key: String = "") =
  NewNotification(app, """{"title":"$title"}""", key)

internal fun Outbox.add(vararg titles: String) = titles.forEach { add(waiting(it)) }

internal fun Outbox.titles(): List<String> =
  nextBatch(mostItems = 100_000, mostBytes = Int.MAX_VALUE)?.items.orEmpty()
    .map { it.body.removePrefix("""{"title":"""").removeSuffix(""""}""") }
