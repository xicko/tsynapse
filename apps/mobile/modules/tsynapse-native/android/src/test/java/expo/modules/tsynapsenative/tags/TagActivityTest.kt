package expo.modules.tsynapsenative.tags

import android.app.KeyguardManager
import android.content.Intent
import android.nfc.NfcAdapter
import android.os.Bundle
import android.os.Looper
import android.widget.TextView
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.testing.ReceivedRequest
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.android.controller.ActivityController
import java.time.Duration

private const val PATIENCE = 5_000L

@RunWith(RobolectricTestRunner::class)
class TagActivityTest {
  private val services = TestServices()
  private val taps: List<ReceivedRequest>
    get() = services.hub.requests.filter { it.path == "/api/v1/tag-taps" }
  private var opened: ActivityController<TagActivity>? = null

  @Before
  fun connect() {
    services.current.settings.useHub(services.hub.url)
    services.current.appLock.use(null)
    services.hub.respond = { answer("done", "Waking desk") }
  }

  @After
  fun close() {
    opened?.pause()?.stop()?.destroy()
    services.close()
  }

  private fun answer(state: String, message: String) =
    TestHub.json("""{"state":"$state","message":"$message"}""")

  private fun problem(status: Int, detail: String, kind: String = "about:blank"): MockResponse =
    TestHub.problem(status).setBody("""{"status":$status,"type":"$kind","detail":"$detail"}""")

  private fun tapOf(code: String) = Intent(context, TagActivity::class.java)
    .setAction(NfcAdapter.ACTION_NDEF_DISCOVERED)
    .putExtra(NfcAdapter.EXTRA_NDEF_MESSAGES, arrayOf(messageOf(code, "dev.example.tsynapse")))

  private fun tap(intent: Intent = tapOf(CODE), restored: Bundle? = null): TagActivity {
    val controller = Robolectric.buildActivity(TagActivity::class.java, intent)
    opened = controller
    controller.create(restored)
    if (!controller.get().isFinishing) controller.start().resume().visible()
    return controller.get()
  }

  private val TagActivity.message: String
    get() = findViewById<TextView>(R.id.tsynapse_card_message).text.toString()

  private fun eventually(description: String, isTrue: () -> Boolean) {
    val end = System.currentTimeMillis() + PATIENCE
    while (!isTrue()) {
      check(System.currentTimeMillis() < end) { "waited too long until $description" }
      Thread.sleep(10)
      shadowOf(Looper.getMainLooper()).idle()
    }
  }

  private fun wantMessage(activity: TagActivity, message: String) =
    eventually("it says $message, not ${activity.message}") { activity.message == message }

  @Test
  fun `a tap is done and the window closes by itself`() {
    val window = tap()
    wantMessage(window, "Waking desk")
    assertEquals(CODE, taps.single().json.getString("code"))
    assertFalse(taps.single().json.getBoolean("locked"))
    assertFalse(window.isFinishing)
    shadowOf(Looper.getMainLooper()).idleFor(Duration.ofSeconds(3))
    assertTrue(window.isFinishing)
  }

  @Test
  fun `the same sticker counts once while the window is open, another one counts`() {
    val window = tap()
    wantMessage(window, "Waking desk")
    checkNotNull(opened).newIntent(tapOf(CODE))
    services.hub.respond = { answer("done", "Started Report") }
    checkNotNull(opened).newIntent(tapOf(OTHER_CODE))
    wantMessage(window, "Started Report")
    assertEquals(listOf(CODE, OTHER_CODE), taps.map { it.json.getString("code") })
  }

  @Test
  fun `a refusal is said in the words of the hub and can be tried again at once`() {
    services.hub.respond = { problem(429, "woken less than a minute ago") }
    val window = tap()
    wantMessage(window, "Nothing was done: woken less than a minute ago")
    services.hub.respond = { answer("done", "Waking desk") }
    checkNotNull(opened).newIntent(tapOf(CODE))
    wantMessage(window, "Waking desk")
  }

  @Test
  fun `an unknown tag and a hub without tags are told apart`() {
    services.hub.respond = { problem(404, "the hub does not know this tag", "urn:tsynapse:unknown-tag") }
    wantMessage(tap(), "Nothing was done: the hub does not know this tag")
    services.hub.respond = { problem(404, "Not Found") }
    wantMessage(tap(), "Your hub is too old for tags. Update it.")
  }

  @Test
  fun `a hub that does not answer is said and nothing is kept`() {
    services.hub.respond = { MockResponse().setResponseCode(502) }
    wantMessage(tap(), "The hub did not answer. Nothing is kept for later.")
    assertEquals(1, taps.size)
  }

  @Test
  fun `with the app lock a prompt waits for the owner`() {
    services.current.appLock.use(5)
    shadowOf(context.getSystemService(KeyguardManager::class.java)).setIsDeviceSecure(true)
    services.hub.respond = { request ->
      if (request.json.getBoolean("locked")) answer("locked", "Unlock tsynapse to start Report") else null
    }
    val window = tap()
    wantMessage(window, "Unlock tsynapse to start Report")
    assertTrue(taps.single().json.getBoolean("locked"))
  }

  @Test
  fun `a window that Android opens again taps nothing`() {
    assertTrue(tap(restored = Bundle()).isFinishing)
    assertTrue(tap(Intent(context, TagActivity::class.java)).isFinishing)
    shadowOf(context.getSystemService(KeyguardManager::class.java)).setIsDeviceLocked(true)
    assertTrue(tap().isFinishing)
    assertTrue(taps.isEmpty())
  }
}
