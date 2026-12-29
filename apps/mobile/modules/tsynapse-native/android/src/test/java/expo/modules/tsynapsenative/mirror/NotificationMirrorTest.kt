package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.storage.Ending
import expo.modules.tsynapsenative.storage.SentReport
import expo.modules.tsynapsenative.storage.ShownNotifications
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowLog
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

private const val GATHERING = 200L

@RunWith(RobolectricTestRunner::class)
class NotificationMirrorTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val outbox = fixture.outbox
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
  private val postponed = AtomicInteger()
  private val pause = DeliveryPause { 0 }
  private val mirror = NotificationMirror(
    filter = NotificationFilter(context.packageName),
    reader = NotificationReader(context.packageManager),
    keeper = NotificationKeeper(ShownNotifications(fixture.database), outbox, fixture.removals),
    delivery = OutboxDelivery(outbox, fixture.link, SentReport(fixture.database), fixture.report, { "ok" }, pause = pause),
    pause = pause,
    scope = scope,
    inOrder = Dispatchers.IO.limitedParallelism(1),
    deliverLater = { postponed.incrementAndGet() },
    gatheringMillis = GATHERING,
  )

  @After
  fun close() {
    scope.cancel()
    fixture.close()
  }

  private fun bodies() = hub.storedText("body")

  @Test
  fun `sends a notification to the hub`() {
    mirror.posted(posted())
    waitUntil("the hub has it") { bodies() == listOf("Lunch?") }
    waitUntil("nothing waits") { outbox.size == 0 }
    assertEquals(0, postponed.get())
  }

  @Test
  fun `keeps the order of quick messages and gathers them`() {
    val texts = (1..20).map { "message $it" }
    val start = System.nanoTime()
    texts.forEachIndexed { index, text -> mirror.posted(posted(text = text, id = index)) }
    waitUntil("the hub has all") { bodies().size == texts.size }
    assertEquals(texts, bodies())
    val pauses = TimeUnit.NANOSECONDS.toMillis(System.nanoTime() - start) / GATHERING
    assertTrue("${hub.batchSizes} in $pauses pauses", hub.batchSizes.size <= pauses + 1)
  }

  @Test
  fun `a code waits neither for others nor for the next attempt`() {
    hub.respond = { TestHub.problem(503) }
    mirror.posted(posted())
    waitUntil("the hub was asked in vain") { postponed.get() == 1 }
    hub.respond = { null }
    pause.begin()
    mirror.posted(posted(text = "Your code is 482913", id = 2))
    waitUntil("the hub has both") { bodies() == listOf("Lunch?", "Your code is 482913") }
  }

  @Test
  fun `hurries with what may be a code, and only then`() {
    val texts = mapOf(
      "Your code is 482 913" to true,
      "Tanii kod 4829" to true,
      "Нэг удаагийн нууц үг: 482913" to true,
      "Use X7K9QP to verify it is you" to true,
      "Dinner at 1830?" to false,
      "Never share your code" to false,
    )
    assertEquals(texts, texts.mapValues { (text, _) -> mayHoldCode(text) })
  }

  @Test
  fun `sends the same notification once, and again when it changes or comes back`() {
    mirror.posted(posted())
    mirror.posted(posted(postTime = 1_767_323_099_000))
    mirror.posted(posted(text = "Dinner?"))
    mirror.posted(posted(text = "Dinner?", shownTime = 2_000))
    mirror.removed(posted(), ending = Ending.SWIPED)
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
  fun `stores what arrives while the hub is away and tries once`() {
    hub.respond = { TestHub.problem(503) }
    mirror.posted(posted())
    waitUntil("a later delivery is planned") { postponed.get() == 1 }
    repeat(24) { mirror.posted(posted(text = "message $it", id = it + 2)) }
    waitUntil("all are stored") { outbox.size == 25 }
    Thread.sleep(2 * GATHERING)
    assertEquals(1, hub.requests.size)
    assertEquals(1, postponed.get())
  }

  @Test
  fun `sends what waits when the network is back, once for many changes`() {
    hub.respond = { TestHub.problem(503) }
    mirror.posted(posted())
    waitUntil("a later delivery is planned") { postponed.get() == 1 }
    hub.respond = { null }
    hub.requests.clear()
    repeat(10) { mirror.networkArrived() }
    waitUntil("the hub has it") { bodies() == listOf("Lunch?") }
    Thread.sleep(2 * GATHERING)
    assertEquals(1, hub.mirrored.size)
  }

  @Test
  fun `a network without anything waiting asks the hub nothing`() {
    mirror.networkArrived()
    Thread.sleep(3 * GATHERING)
    assertTrue(hub.requests.isEmpty())
  }

  @Test
  fun `the opened app tells the hub once how the phone is`() {
    val reports = { hub.requests.count { it.path.endsWith("/batch") } }
    mirror.appCameToFront()
    waitUntil("the hub knows it") { reports() == 1 }
    Thread.sleep(2 * GATHERING)
    mirror.appCameToFront()
    Thread.sleep(3 * GATHERING)
    assertEquals(1, reports())
  }

  @Test
  fun `keeps in memory what the storage refuses and stores it later`() {
    fixture.database.writableDatabase.execSQL("ALTER TABLE waiting RENAME TO away")
    mirror.posted(posted())
    waitUntil("the failure is logged") { ShadowLog.getLogs().any { "storing a notification failed" in it.msg } }
    fixture.database.writableDatabase.execSQL("ALTER TABLE away RENAME TO waiting")
    mirror.posted(posted(text = "Dinner?"))
    waitUntil("both arrive") { bodies() == listOf("Lunch?", "Dinner?") }
  }

  @Test
  fun `never logs the text of a notification`() {
    hub.respond = { if (it.path.endsWith("/me")) null else TestHub.problem(422) }
    mirror.posted(posted(title = "secret title", text = "secret body"))
    waitUntil("the hub refused it") { ShadowLog.getLogs().any { "refused" in it.msg } }
    assertFalse(ShadowLog.getLogs().any { "secret" in "${it.msg} ${it.throwable}" })
  }
}
