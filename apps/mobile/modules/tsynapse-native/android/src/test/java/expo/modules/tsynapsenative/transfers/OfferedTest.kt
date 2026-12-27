package expo.modules.tsynapsenative.transfers

import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.SocketPolicy
import okio.Buffer
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.CopyOnWriteArrayList

private const val FILE = "file-1"
private const val ID = "download-$FILE"
private const val SAVED = "Movies/tsynapse/film.mp4"

@RunWith(RobolectricTestRunner::class)
class OfferedTest {
  private val test = TransfersFixture(savesIntoFolders = true)
  private val hub = test.hub
  private val sender = FakeFileHub(receiverKey = "it-is-me")
  private val content = bytes(3 shl 20)
  private val inbox = Inbox(context, test.settings, test.link, test.transfers)

  @Before
  fun meetTheHub() {
    test.settings.rememberDevice(hub.url, "phone-1", onTailnet = false)
    test.scope.launch { inbox.follow(test.transfers.endings) }
    test.hold()
  }

  @After
  fun close() {
    sender.close()
    test.close()
  }

  private fun look() = runBlocking { inbox.look() }

  private fun offer(key: String = "sender-key") = hub.offerFor("phone-1", FILE, "film.mp4", content, sender, key)

  private fun hubHasIt() {
    hub.withdraw(FILE)
    hub.putFor("phone-1", FILE, "film.mp4", "video/mp4", content)
  }

  private fun breakOffOnceAndThenAnswer(answer: () -> MockResponse?) {
    var isFirst = true
    sender.before = {
      if (isFirst) {
        isFirst = false
        MockResponse().setBody(Buffer().write(content)).setSocketPolicy(SocketPolicy.DISCONNECT_DURING_RESPONSE_BODY)
      } else {
        answer()
      }
    }
  }

  private fun waitUntilSaved() {
    waitUntil("the hub knows") { hub.deliveries.lastOrNull() == FILE to null }
    assertArrayEquals(content, test.folders.shown.getValue(SAVED).content)
  }

  @Test
  fun `fetches the file from the one who sends it`() {
    val keys = CopyOnWriteArrayList<String?>()
    sender.before = { request -> null.also { keys += request.getHeader("Authorization") } }
    offer()
    assertTrue(look())
    waitUntilSaved()
    assertEquals(listOf<String?>("Bearer sender-key"), keys)
    assertEquals(Way.DIRECT, test.find(ID)?.way)
    assertTrue(hub.calls("GET /api/v1/files").isEmpty())
  }

  @Test
  fun `goes on at its last byte when the way to the sender breaks off`() {
    breakOffOnceAndThenAnswer { null }
    offer()
    look()
    waitUntilSaved()
    assertEquals(2, sender.calls.size)
    assertTrue(hub.calls("GET /api/v1/files").isEmpty())
  }

  @Test
  fun `the hub hands out the rest when the sender cannot be reached any more`() {
    breakOffOnceAndThenAnswer { problem(404) }
    offer()
    look()
    waitUntil("it does not ask the sender any more") { sender.calls.size == 4 && test.phaseOf(ID) == Phase.WAITING }
    val done = checkNotNull(test.find(ID)).done
    assertTrue(done > 0)
    val ranges = CopyOnWriteArrayList<String?>()
    hub.before = { request ->
      if (request.path.orEmpty().endsWith("/content")) ranges += request.getHeader("Range")
      null
    }
    hubHasIt()
    look()
    waitUntilSaved()
    assertEquals(listOf<String?>("bytes=$done-"), ranges)
    assertEquals(Way.HUB, test.find(ID)?.way)
  }

  @Test
  fun `takes no byte from somebody else who answers there`() {
    sender.answersWith = "somebody else"
    offer()
    look()
    waitUntil("it does not ask there any more") { sender.calls.size == 3 && test.phaseOf(ID) == Phase.WAITING }
    assertEquals(0L, test.find(ID)?.done)
    hubHasIt()
    look()
    waitUntilSaved()
  }

  @Test
  fun `goes on without the hub, and tells it later`() {
    breakOffOnceAndThenAnswer { null }
    offer()
    var isAway = false
    hub.before = { request ->
      if (sender.calls.isNotEmpty() && !hasFinished()) isAway = true
      if (isAway && request.method != "PUT") problem(503) else null
    }
    look()
    waitUntil("it is here") { hasFinished() }
    hub.before = { null }
    waitUntil("the hub knows") { look() && hub.deliveries.isNotEmpty() }
    assertArrayEquals(content, test.folders.shown.getValue(SAVED).content)
  }

  private fun hasFinished() = test.find(ID)?.state == State.FINISHED

  @Test
  fun `keeps what arrived when the sender goes away, and goes on when it is back`() {
    breakOffOnceAndThenAnswer { problem(404) }
    offer()
    look()
    waitUntil("a part arrived") { (test.find(ID)?.done ?: 0) > 0 }
    hub.withdraw(FILE)
    assertEquals(Outcome.STOPPED, test.waitForEnd(ID))
    assertEquals(Problem.SENDER_GONE, test.find(ID)?.problem)
    val done = checkNotNull(test.find(ID)).done
    val ranges = CopyOnWriteArrayList<String?>()
    sender.before = { request -> null.also { ranges += request.getHeader("Range") } }
    offer(key = "another-key")
    look()
    waitUntilSaved()
    assertEquals(listOf<String?>("bytes=$done-"), ranges)
  }

  @Test
  fun `forgets what was taken back before a byte arrived`() {
    sender.before = { problem(404) }
    offer()
    look()
    waitUntil("it asked") { sender.calls.isNotEmpty() }
    hub.withdraw(FILE)
    look()
    waitUntil("it is forgotten") { test.find(ID) == null }
    assertTrue(test.endings.isEmpty())
  }

  @Test
  fun `what arrived damaged comes again through the hub`() {
    offer()
    sender.files[FILE] = content.reversedArray()
    look()
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    assertEquals(FILE to "what arrived was damaged", hub.deliveries.single())
    hubHasIt()
    look()
    waitUntilSaved()
  }

  @Test
  fun `an older hub is asked without the offers`() {
    hub.before = { if ("offered" in it.path.orEmpty()) problem(422) else null }
    hubHasIt()
    assertTrue(look())
    waitUntilSaved()
  }

  @Test
  fun `the keys are in no text`() {
    val peer = Peer("http://100.64.0.1:7421", senderKey = "sender-key", receiverKey = "it-is-me")
    assertFalse("key" in "$peer ${Introduction(peer, "upload-1")}")
    assertNull(Regex("it-is-me").find("$peer"))
  }
}
