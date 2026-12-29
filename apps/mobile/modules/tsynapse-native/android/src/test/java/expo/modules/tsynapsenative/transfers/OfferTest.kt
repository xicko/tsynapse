package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.SocketPolicy
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowSystemClock
import java.io.IOException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.SocketException
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger
import kotlin.concurrent.thread
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.minutes
import kotlin.time.TimeSource

private const val FILM = "film.mp4"
private const val SONG = "song.mp3"
private val pocket = Recipient("phone-2", "Pocket", isPhone = true)
private val patient = OfferWaits(
  comes = 1.minutes,
  silent = 1.minutes,
  settles = 1.minutes,
  soon = 10.milliseconds,
  later = 20.milliseconds,
  seldom = 20.milliseconds,
)

private class FragileListener(address: InetAddress) : ServerSocket(0, 16, address) {
  @Volatile
  var fails = false

  override fun accept(): Socket {
    val visitor = super.accept()
    if (!fails) return visitor
    visitor.close()
    throw SocketException("Software caused connection abort")
  }
}

@RunWith(RobolectricTestRunner::class)
class OfferTest {
  private val client = OkHttpClient()
  private val content = bytes(3 shl 20)
  private var test = TransfersFixture(offers = patient, handsOutFiles = true)

  private val hub: FakeFileHub
    get() = test.hub

  @After
  fun close() = test.close()

  private fun startWith(waits: OfferWaits) {
    test.close()
    test = TransfersFixture(offers = waits, handsOutFiles = true)
  }

  private fun send(name: String = FILM): FakeFileHub.Made {
    val before = hub.made.keys.toSet()
    test.hold()
    test.upload(name, content, pocket)
    waitUntil("$name is offered") { (hub.made.keys - before).isNotEmpty() }
    return hub.made.getValue((hub.made.keys - before).single())
  }

  private fun fetch(
    offer: FakeFileHub.Made,
    key: String = offer.fetchKey,
    id: String = offer.id,
    change: Request.Builder.() -> Request.Builder = { this },
  ): Response {
    val address = "http://127.0.0.1:${offer.port}/api/v1/files/$id/content"
    val request = Request.Builder().url(address).header("Authorization", "Bearer $key").change().build()
    return client.newCall(request).execute()
  }

  private fun fetchOnceReady(offer: FakeFileHub.Made): ByteArray? {
    var fetched: ByteArray? = null
    waitUntil("the file is handed out") {
      fetched = try {
        fetch(offer).use { answer -> answer.body?.bytes().takeIf { answer.code == 200 } }
      } catch (_: IOException) {
        null
      }
      fetched != null
    }
    return fetched
  }

  private fun takeWhenWithdrawn(offer: FakeFileHub.Made, answer: MockResponse? = null) {
    hub.before = { request -> if (request.method == "DELETE") answer.also { offer.state = "taken" } else null }
  }

  private fun isDoorOpen(port: Int): Boolean = try {
    Socket().use { it.connect(InetSocketAddress("127.0.0.1", port), 1_000) }
    true
  } catch (_: IOException) {
    false
  }

  private fun assertSentThroughHub(id: String) {
    assertEquals(Outcome.SENT, test.waitForEnd(id))
    assertArrayEquals(content, hub.content(id))
    assertEquals(Way.HUB, test.find(id)?.way)
  }

  @Test
  fun `until two phones have tried it, a phone opens no door and sends over the hub`() {
    test.close()
    test = TransfersFixture()
    test.hold()
    test.upload(FILM, content, pocket)
    assertSentThroughHub(FILM)
    assertTrue(hub.made.isEmpty())
    assertEquals(0, test.timesAskedForAddress.get())
  }

  @Test
  fun `the other phone fetches the file from this one`() {
    val offer = send()
    assertArrayEquals(content, fetchOnceReady(offer))
    waitUntil("it says that the file goes straight") { test.find(FILM)?.way == Way.DIRECT }
    assertEquals(State.RUNNABLE, test.find(FILM)?.state)
    offer.state = "taken"
    assertEquals(Outcome.SENT, test.waitForEnd(FILM))
    assertEquals(content.size.toLong(), test.find(FILM)?.done)
    assertTrue(hub.uploads.isEmpty())
    waitUntil("nothing listens any more") { !isDoorOpen(offer.port) }
  }

  @Test
  fun `hands out the rest to a phone that has a part`() {
    val offer = send()
    fetchOnceReady(offer)
    fetch(offer) { header("Range", "bytes=1000000-") }.use { answer ->
      assertEquals(206, answer.code)
      assertEquals("bytes 1000000-${content.size - 1}/${content.size}", answer.header("Content-Range"))
      assertEquals(offer.proofKey, answer.header("Upload-Receiver"))
      assertArrayEquals(content.copyOfRange(1_000_000, content.size), answer.body?.bytes())
    }
    fetch(offer) { header("Range", "bytes=${content.size}-") }.use { assertEquals(416, it.code) }
  }

  @Test
  fun `the app on the other phone understands it`() = runBlocking {
    val offer = send()
    fetchOnceReady(offer)
    val api = FileApi(test.guard)
    val sender = Peer("http://127.0.0.1:${offer.port}", offer.fetchKey, offer.proofKey)
    val rest = api.download(sender, offer.id, 5) { it.body?.bytes() }
    assertArrayEquals(content.copyOfRange(5, content.size), rest)
  }

  @Test
  fun `everybody else gets nothing`() {
    val offer = send()
    fetchOnceReady(offer)
    val refused = mapOf(
      "another key" to { fetch(offer, key = "another-key") },
      "no key" to { fetch(offer) { removeHeader("Authorization") } },
      "another file" to { fetch(offer, id = "offer-of-somebody") },
      "a request that sends" to { fetch(offer) { post("a".toRequestBody()) } },
      "another host" to { fetch(offer) { header("Host", "tsynapse.example:${offer.port}") } },
      "another port" to { fetch(offer) { header("Host", "127.0.0.1:1") } },
    )
    for ((name, ask) in refused) {
      ask().use { answer ->
        assertEquals(name, if ("host" in name || "port" in name) 421 else 404, answer.code)
        assertNull(name, answer.header("Upload-Receiver"))
        assertFalse(name, answer.body?.string().orEmpty().contains(offer.fetchKey))
      }
    }
  }

  @Test
  fun `hangs up on another device before it says a word`() {
    hub.recipientAddress = "100.64.0.6"
    val offer = send()
    waitUntil("the door is open") { isDoorOpen(offer.port) }
    assertThrows(IOException::class.java) { fetch(offer).close() }
    assertNull(test.find(FILM)?.way)
  }

  @Test
  fun `goes on with the same offer after the process ended`() {
    val offer = send()
    fetchOnceReady(offer)
    waitUntil("it says how far it is") { test.find(FILM)?.way == Way.DIRECT }
    test.killProcess()
    waitUntil("nothing listens") { !isDoorOpen(offer.port) }
    test.hold()
    waitUntil("it is offered again") { hub.made.getValue(offer.id) !== offer }
    val again = hub.made.getValue(offer.id)
    fetchOnceReady(again)
    fetch(again) { header("Range", "bytes=1000000-") }.use { answer ->
      assertArrayEquals(content.copyOfRange(1_000_000, content.size), answer.body?.bytes())
    }
    again.state = "taken"
    assertEquals(Outcome.SENT, test.waitForEnd(FILM))
    assertTrue(hub.uploads.isEmpty())
  }

  @Test
  fun `hands the file out on and on while the network changes`() {
    val offer = send()
    fetchOnceReady(offer)
    fetch(offer).use { answer ->
      val source = checkNotNull(answer.body).source()
      val begun = source.readByteArray(1_000_000)
      test.transfers.engine.wake()
      assertArrayEquals(content, begun + source.readByteArray())
    }
    assertEquals(1, hub.made.size)
  }

  @Test
  fun `the hub takes over when nobody comes`() {
    startWith(patient.copy(comes = 300.milliseconds))
    val offer = send()
    assertSentThroughHub(FILM)
    waitUntil("the offer is withdrawn") { offer.state == "closed" }
  }

  @Test
  fun `waits only once for a phone that is absent, and again a while later`() {
    val fetcher = Fetcher()
    val file = ReadyFile(
      size = 1,
      fetcher = fetcher,
      sha256 = "",
      terms = OfferTerms("", "", ""),
      lasts = 5.minutes,
      open = { error("nobody reads it") },
      isUnchanged = { true },
      mayGoOn = { true },
      progressed = {},
    )
    assertTrue(file.quietIn(patient).isPositive())
    fetcher.missedAt = TimeSource.Monotonic.markNow()
    assertEquals(Duration.ZERO, file.quietIn(patient))
    assertTrue(file.quietIn(patient.copy(absent = Duration.ZERO)).isPositive())
  }

  @Test
  fun `a phone that wakes late ends the upload`() {
    startWith(patient.copy(comes = Duration.ZERO))
    hub.before = { if (it.method == "PATCH" && hub.sizesOfChunks.size == 2) problem(503) else null }
    val offer = send()
    waitUntil("the hub has a part") { hub.sizesOfChunks.size == 2 }
    assertArrayEquals(content, fetchOnceReady(offer))
    waitUntil("it goes straight") { test.find(FILM)?.way == Way.DIRECT }
    offer.state = "taken"
    assertEquals(Outcome.SENT, test.waitForEnd(FILM))
    assertEquals(2, hub.sizesOfChunks.size)
  }

  @Test
  fun `the hub takes over when the phone falls silent in the middle`() {
    startWith(patient.copy(silent = 300.milliseconds, settles = 300.milliseconds))
    val offer = send()
    waitUntil("the door is open") { isDoorOpen(offer.port) }
    waitUntil("a part is handed out") {
      runCatching { fetch(offer).use { it.body?.source()?.readByteArray(1_000) } }.isSuccess
    }
    assertSentThroughHub(FILM)
  }

  @Test
  fun `the hub takes over when the phone only fetches the beginning again and again`() {
    startWith(patient.copy(silent = 500.milliseconds, settles = 500.milliseconds))
    val offer = send()
    val isOver = AtomicBoolean()
    val fetching = thread {
      while (!isOver.get()) runCatching { fetch(offer).use { it.body?.source()?.readByteArray(1_000) } }
    }
    try {
      assertSentThroughHub(FILM)
    } finally {
      isOver.set(true)
      fetching.join()
    }
  }

  @Test
  fun `hands nothing out when the hub is away for longer than an offer lasts`() {
    val offer = send()
    fetchOnceReady(offer)
    val unanswered = AtomicInteger()
    hub.before = {
      unanswered.incrementAndGet()
      MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST)
    }
    waitUntil("the hub is away") { unanswered.get() > 3 }
    ShadowSystemClock.advanceBy(5, TimeUnit.MINUTES)
    assertTrue(runCatching { fetch(offer).close() }.isFailure)
    waitUntil("nothing listens") { !isDoorOpen(offer.port) }
    hub.before = { null }
    waitUntil("it is offered again") { hub.made.getValue(offer.id) !== offer }
    assertArrayEquals(content, fetchOnceReady(hub.made.getValue(offer.id)))
  }

  @Test
  fun `keeps no door open while the hub does not answer`() {
    val ports = CopyOnWriteArrayList<Int>()
    hub.before = {
      if (it.path.orEmpty().endsWith("file-offers")) {
        ports += JSONObject(it.body.readUtf8()).getInt("port")
        MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST)
      } else {
        null
      }
    }
    test.hold()
    test.upload(FILM, content, pocket)
    waitUntil("it asks behind a new door each time") { ports.distinct().size > 2 }
    assertFalse(isDoorOpen(ports.first()))
    hub.before = { null }
    waitUntil("it is offered") { hub.made.isNotEmpty() }
    assertArrayEquals(content, fetchOnceReady(hub.made.values.single()))
  }

  @Test
  fun `opens another door when this phone gets another address`() {
    val offer = send()
    waitUntil("the door is open") { isDoorOpen(offer.port) }
    test.tailnetAddress = InetAddress.getByName("0.0.0.0")
    waitUntil("it is offered again") { hub.made.getValue(offer.id).port != offer.port }
    waitUntil("the old door is closed") { !isDoorOpen(offer.port) }
  }

  @Test
  fun `the next file and the running one go straight after accepting failed once`() {
    val listeners = CopyOnWriteArrayList<FragileListener>()
    test.close()
    test = TransfersFixture(
      offers = patient,
      handsOutFiles = true,
      listen = { address -> FragileListener(address).also(listeners::add) },
    )
    val film = send()
    listeners.single().fails = true
    waitUntil("nobody listens there any more") { !isDoorOpen(film.port) }

    val song = send(SONG)
    assertNotEquals(film.port, song.port)
    assertArrayEquals(content, fetchOnceReady(song))
    waitUntil("the first file is offered again") { hub.made.getValue(film.id).port == song.port }
    val filmAgain = hub.made.getValue(film.id)
    assertArrayEquals(content, fetchOnceReady(filmAgain))

    song.state = "taken"
    filmAgain.state = "taken"
    assertEquals(Outcome.SENT, test.waitForEnd(SONG))
    assertEquals(Outcome.SENT, test.waitForEnd(FILM))
    assertTrue(hub.uploads.isEmpty())
  }

  @Test
  fun `a phone that cannot take it gets it through the hub`() {
    val offer = send()
    offer.problem = "there is no space for it"
    offer.state = "closed"
    assertSentThroughHub(FILM)
  }

  @Test
  fun `offers it again when the hub closed the offer meanwhile`() {
    val offer = send()
    offer.state = "closed"
    waitUntil("it is offered again") { hub.made.getValue(offer.id) !== offer }
    assertArrayEquals(content, fetchOnceReady(hub.made.getValue(offer.id)))
  }

  @Test
  fun `takes the way over the hub when the hub offers nothing`() {
    hub.before = { if (it.path.orEmpty().endsWith("file-offers")) problem(409) else null }
    test.hold()
    test.upload(FILM, content, pocket)
    assertSentThroughHub(FILM)
  }

  @Test
  fun `takes the way over the hub when an older hub does not say who may fetch`() {
    hub.recipientAddress = null
    val offer = send()
    assertSentThroughHub(FILM)
    assertFalse(isDoorOpen(offer.port))
  }

  @Test
  fun `offers nothing without an address on the tailnet`() {
    test.tailnetAddress = null
    test.hold()
    test.upload(FILM, content, pocket)
    assertSentThroughHub(FILM)
    assertTrue(hub.made.isEmpty())
  }

  @Test
  fun `a cancelled file is not handed out any more`() {
    val offer = send()
    fetchOnceReady(offer)
    runBlocking { test.transfers.engine.cancel(listOf(FILM)) }
    waitUntil("it is forgotten") { test.find(FILM) == null }
    assertEquals("closed", offer.state)
    assertFalse(isDoorOpen(offer.port))
    assertTrue(test.endings.isEmpty())
  }

  @Test
  fun `says when it is too late to cancel`() {
    startWith(patient.copy(later = 1.minutes, soon = 1.minutes))
    val offer = send()
    fetchOnceReady(offer)
    takeWhenWithdrawn(offer)
    runBlocking { test.transfers.engine.cancel(listOf(FILM)) }
    assertEquals(Outcome.TOO_LATE, test.waitForEnd(FILM))
  }

  @Test
  fun `says when it is too late, also when the hub refuses to end the offer`() {
    startWith(patient.copy(later = 1.minutes, soon = 1.minutes))
    val offer = send()
    fetchOnceReady(offer)
    takeWhenWithdrawn(offer, answer = problem(403))
    runBlocking { test.transfers.engine.cancel(listOf(FILM)) }
    assertEquals(Outcome.TOO_LATE, test.waitForEnd(FILM))
  }

  @Test
  fun `a file that changed is not handed out`() {
    val offer = send()
    fetchOnceReady(offer)
    test.provider.stored.getValue(FILM).modifiedAt = 2_000
    assertNotEquals(200, runCatching { fetch(offer).use { it.code } }.getOrNull())
    assertEquals(Outcome.STOPPED, test.waitForEnd(FILM))
    assertEquals(Problem.FILE_CHANGED, test.find(FILM)?.problem)
    waitUntil("the offer is withdrawn") { offer.state == "closed" }
  }

  @Test
  fun `waits for Wi-Fi like an upload`() {
    val offer = send()
    test.isMetered = true
    waitUntil("it waits") { test.phaseOf(FILM) == Phase.WAITING_FOR_WIFI }
    waitUntil("nothing listens") { !isDoorOpen(offer.port) }
    test.isMetered = false
    waitUntil("it is offered again") { hub.made.getValue(offer.id).port != offer.port }
    assertArrayEquals(content, fetchOnceReady(hub.made.getValue(offer.id)))
  }

  @Test
  fun `the keys are in no text`() {
    val terms = OfferTerms("100.64.0.6", fetchKey = "fetch-me", proofKey = "it-is-me")
    assertFalse(Regex("fetch-me|it-is-me").containsMatchIn("$terms ${Offer("offer-1", terms = terms)}"))
  }
}
