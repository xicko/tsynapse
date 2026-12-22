package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowLog
import java.util.concurrent.atomic.AtomicInteger

private const val PATIENCE = 5_000L

@RunWith(RobolectricTestRunner::class)
class NotificationMirrorTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val outbox = fixture.outbox
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
  private val postponed = AtomicInteger()
  private val mirror = NotificationMirror(
    filter = NotificationFilter(context.packageName),
    reader = NotificationReader(context.packageManager),
    outbox = outbox,
    delivery = Delivery(outbox, fixture.link),
    scope = scope,
    inOrder = Dispatchers.IO.limitedParallelism(1),
    deliverLater = { postponed.incrementAndGet() },
  )

  @After
  fun close() {
    scope.cancel()
    fixture.close()
  }

  private fun bodies() = hub.mirrored.map { it.json.optString("body") }

  private fun waitUntil(description: String, isTrue: () -> Boolean) {
    val end = System.currentTimeMillis() + PATIENCE
    while (!isTrue()) {
      check(System.currentTimeMillis() < end) { "waited too long until $description" }
      Thread.sleep(10)
    }
  }

  @Test
  fun `sends a notification to the hub`() {
    mirror.posted(posted())
    waitUntil("the hub has it") { bodies() == listOf("Lunch?") }
    waitUntil("nothing waits") { outbox.size == 0 }
    assertEquals(0, postponed.get())
  }

  @Test
  fun `keeps the order of quick messages`() {
    val texts = (1..20).map { "message $it" }
    texts.forEachIndexed { index, text -> mirror.posted(posted(text = text, id = index)) }
    waitUntil("the hub has all") { bodies().size == texts.size }
    assertEquals(texts, bodies())
  }

  @Test
  fun `sends the same notification once, and again when it changes or comes back`() {
    mirror.posted(posted())
    mirror.posted(posted(postTime = 1_767_323_099_000))
    mirror.posted(posted(text = "Dinner?"))
    mirror.posted(posted(text = "Dinner?", shownTime = 2_000))
    mirror.removed(posted())
    mirror.posted(posted(text = "Dinner?", shownTime = 2_000))
    mirror.posted(posted(text = "end", id = 9))
    waitUntil("the last one arrives") { bodies().lastOrNull() == "end" }
    assertEquals(listOf("Lunch?", "Dinner?", "Dinner?", "Dinner?", "end"), bodies())
  }

  @Test
  fun `sends nothing that the filter skips`() {
    mirror.posted(posted(app = context.packageName))
    mirror.posted(posted(app = "io.heckel.ntfy"))
    mirror.posted(posted(title = null, text = null))
    mirror.posted(posted(text = "end", id = 9))
    waitUntil("the last one arrives") { bodies().isNotEmpty() }
    assertEquals(listOf("end"), bodies())
  }

  @Test
  fun `keeps a notification and tries later when the hub is away`() {
    hub.respond = { TestHub.problem(503) }
    mirror.posted(posted())
    waitUntil("a later delivery is planned") { postponed.get() == 1 }
    assertEquals(1, outbox.size)
  }

  @Test
  fun `goes on after the storage failed`() {
    fixture.database.writableDatabase.execSQL("ALTER TABLE waiting RENAME TO away")
    mirror.posted(posted())
    waitUntil("the failure is logged") { ShadowLog.getLogs().any { "storing a notification failed" in it.msg } }
    fixture.database.writableDatabase.execSQL("ALTER TABLE away RENAME TO waiting")
    mirror.posted(posted(text = "Dinner?"))
    waitUntil("the next one arrives") { bodies() == listOf("Dinner?") }
  }

  @Test
  fun `never logs the text of a notification`() {
    hub.respond = { if (it.path.endsWith("/me")) null else TestHub.problem(422) }
    mirror.posted(posted(title = "secret title", text = "secret body"))
    waitUntil("the hub refused it") { ShadowLog.getLogs().any { "refused" in it.msg } }
    assertFalse(ShadowLog.getLogs().any { "secret" in "${it.msg} ${it.throwable}" })
  }
}
