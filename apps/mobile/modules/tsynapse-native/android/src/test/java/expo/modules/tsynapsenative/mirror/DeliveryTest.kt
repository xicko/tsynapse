package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.storage.SentReport
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.ReceivedRequest
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.titles
import expo.modules.tsynapsenative.testing.waiting
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class DeliveryTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val outbox = fixture.outbox
  private var uptime = 0L
  private var clock = 1_767_323_045_678
  private var state = "ok"
  private val pause = DeliveryPause { uptime }
  private val delivery = Delivery(
    outbox,
    fixture.link,
    SentReport(fixture.database, now = { clock }),
    state = { state },
    pause = pause,
    uptime = { uptime },
  )

  @After
  fun close() = fixture.close()

  private fun deliver() = runBlocking { delivery.deliverAll() }

  private fun stored() = hub.storedText("title")

  private fun answerNotifications(answer: (ReceivedRequest) -> MockResponse?) {
    hub.respond = { if (it.notifications.isEmpty()) null else answer(it) }
  }

  @Test
  fun `sends everything in batches of a hundred`() {
    val names = (1..250).map { "n$it" }
    outbox.add(*names.toTypedArray())
    assertTrue(deliver())
    assertEquals(names, stored())
    assertEquals(listOf(100, 100, 50), hub.batchSizes)
    assertEquals(listOf(150, 50, 0), hub.mirrored.map { it.json.getInt("remaining") })
    assertEquals(1, hub.mirrored.map { it.json.getString("queueId") }.toSet().size)
    assertEquals(0, outbox.size)
  }

  @Test
  fun `says what the hub has to know about each one`() {
    outbox.add(waiting("a", key = "one"))
    outbox.add(waiting("b").copy(isMessage = true))
    outbox.dismiss("one")
    assertTrue(deliver())
    val (first, second) = hub.stored
    assertTrue(first.getBoolean("dismissed"))
    assertFalse(first.has("distinct"))
    assertTrue(second.getBoolean("distinct"))
    assertFalse(second.has("dismissed"))
    assertTrue(hub.mirrored.single().json.getString("sentAt").endsWith("Z"))
  }

  private fun reports() = hub.requests.filter { it.isBatch }.map { it.json }

  @Test
  fun `says how it is once, and again when that changes or half a day has passed`() {
    repeat(3) { assertTrue(deliver()) }
    assertEquals(listOf("ok"), reports().map { it.getString("state") })
    assertEquals(0, reports().single().getInt("remaining"))
    assertFalse(reports().single().has("waitingSince"))

    state = "no-access"
    repeat(3) { assertTrue(deliver()) }
    assertEquals(listOf("ok", "no-access"), reports().map { it.getString("state") })

    clock += TimeUnit.HOURS.toMillis(12) - 1
    assertTrue(deliver())
    assertEquals(2, reports().size)
    clock += 1
    assertTrue(deliver())
    assertEquals(3, reports().size)
  }

  @Test
  fun `notifications carry the report with them`() {
    outbox.add("a", "b")
    outbox.leaveOut(1)
    assertTrue(deliver())
    val report = reports().single()
    assertEquals("ok", report.getString("state"))
    assertEquals(1, report.getInt("leftOut"))
    assertTrue(report.getString("waitingSince").endsWith("Z"))
    assertEquals(listOf("b"), stored())
  }

  @Test
  fun `an older hub gets no report and is not asked all the time`() {
    hub.takesBatches = false
    repeat(5) { assertTrue(deliver()) }
    assertEquals(1, reports().size)
  }

  @Test
  fun `a report that does not arrive is no failed delivery`() {
    hub.respond = { TestHub.problem(503) }
    assertTrue(deliver())
    hub.respond = { null }
    hub.requests.clear()
    assertTrue(deliver())
    assertEquals(1, reports().size)
  }

  @Test
  fun `keeps everything while the hub is away`() {
    outbox.add("a", "b")
    hub.respond = { TestHub.problem(503) }
    assertFalse(deliver())
    assertEquals(2, outbox.size)
    hub.respond = { null }
    assertTrue(deliver())
    assertEquals(listOf("a", "b"), stored())
  }

  @Test
  fun `keeps what may be accepted later`() {
    outbox.add("a")
    for (status in listOf(401, 403, 408, 421, 425, 429, 502, 503)) {
      answerNotifications { TestHub.problem(status) }
      assertFalse("$status", deliver())
      assertEquals("$status", 1, outbox.size)
    }
  }

  @Test
  fun `a lost answer stores nothing twice`() {
    val names = (1..30).map { "n$it" }
    outbox.add(*names.toTypedArray())
    var lost = 0
    answerNotifications { batch ->
      hub.store(batch)
      if (lost++ < 3) MockResponse().setResponseCode(502) else null
    }
    repeat(3) { assertFalse(deliver()) }
    outbox.add("new")
    assertTrue(deliver())
    assertEquals(names + "new", stored())
  }

  @Test
  fun `drops only what the hub will never accept and counts it`() {
    val names = (1..40).map { "n$it" }
    outbox.add(*names.toTypedArray())
    answerNotifications { if ("\"n7\"" in it.body) TestHub.problem(422) else null }
    assertTrue(deliver())
    assertEquals(names - "n7", stored())
    assertEquals(0, outbox.size)
    assertEquals(1, outbox.leftOut.single().count)
  }

  @Test
  fun `one notification that breaks the hub does not block the others`() {
    outbox.add("bad", "good", "also good")
    answerNotifications { if ("\"bad\"" in it.body) TestHub.problem(500) else null }
    repeat(3) { assertFalse(deliver()) }
    assertEquals(listOf("good", "also good"), stored())
    assertEquals(listOf("bad"), outbox.titles())
  }

  @Test
  fun `a hub without its database loses nothing`() {
    outbox.add("a", "b", "c")
    answerNotifications { TestHub.problem(500) }
    repeat(20) { assertFalse(deliver()) }
    assertEquals(3, outbox.size)
    hub.respond = { null }
    assertTrue(deliver())
    assertEquals(setOf("a", "b", "c"), stored().toSet())
  }

  @Test
  fun `a slow network gets smaller batches and larger ones again`() {
    outbox.add(*(1..100).map { "n$it" }.toTypedArray())
    hub.respond = { if (it.notifications.size > 30) MockResponse().setResponseCode(504) else null }
    repeat(2) { assertFalse(deliver()) }
    assertTrue(deliver())
    assertEquals(listOf(100, 50, 25, 50, 25, 25, 25), hub.batchSizes)
    assertEquals(100, stored().size)
  }

  @Test
  fun `an older hub gets one at a time and only what it knows`() {
    hub.takesBatches = false
    outbox.add(waiting("a", key = "one"))
    outbox.add(waiting("b").copy(isMessage = true))
    outbox.dismiss("one")
    assertTrue(deliver())
    assertEquals(listOf(setOf("title"), setOf("title")), hub.stored.map { it.keys().asSequence().toSet() })
    assertEquals(1, hub.batchSizes.size)

    hub.takesBatches = true
    outbox.add("c")
    assertTrue(deliver())
    assertEquals(1, hub.batchSizes.size)
    uptime += TimeUnit.HOURS.toMillis(1)
    outbox.add("d")
    assertTrue(deliver())
    assertEquals(2, hub.batchSizes.size)
    assertEquals(listOf("a", "b", "c", "d"), stored())
  }

  @Test
  fun `two deliveries at the same time send everything once`() = runBlocking {
    val names = (1..30).map { "n$it" }
    outbox.add(*names.toTypedArray())
    assertEquals(List(3) { true }, List(3) { async(Dispatchers.IO) { delivery.deliverAll() } }.awaitAll())
    assertEquals(names, stored())
    assertEquals(1, hub.batchSizes.size)
  }

  @Test
  fun `a cancelled delivery loses nothing and frees the way`() = runBlocking {
    outbox.add("a")
    answerNotifications { TestHub.silence() }
    val delivering = async { delivery.deliverAll() }
    withTimeout(5_000) {
      while (hub.mirrored.isEmpty()) delay(10)
      delivering.cancelAndJoin()
    }
    assertEquals(1, outbox.size)
    hub.respond = { null }
    assertTrue(delivery.deliverAll())
    assertEquals(0, outbox.size)
  }

  @Test
  fun `a change to another hub during a delivery sends it nothing of the first`() {
    outbox.add("private")
    TestHub().use { other ->
      other.hubId = "hub-2"
      answerNotifications {
        outbox.add("also private")
        fixture.settings.useHub(other.url)
        null
      }
      repeat(2) { assertTrue(deliver()) }
      assertEquals(listOf("private"), stored())
      assertTrue(other.stored.isEmpty())
      assertEquals(0, outbox.size)
    }
  }

  @Test
  fun `the same hub under another name gets what waited`() {
    outbox.add("a")
    runBlocking { fixture.link.identify(hub.url) }
    fixture.settings.useHub(hub.url.replace("localhost", "127.0.0.1"))
    assertTrue(deliver())
    assertEquals(listOf("a"), stored())
  }

  @Test
  fun `a failure asks for a longer and longer pause`() {
    outbox.add("a")
    hub.respond = { TestHub.problem(503) }
    for (seconds in listOf(30, 60, 120, 240, 300, 300)) {
      assertTrue(pause.isOver)
      deliver()
      uptime += seconds * 1_000 - 1
      assertFalse("$seconds", pause.isOver)
      uptime += 1
    }
    hub.respond = { null }
    deliver()
    assertTrue(pause.isOver)
  }
}
