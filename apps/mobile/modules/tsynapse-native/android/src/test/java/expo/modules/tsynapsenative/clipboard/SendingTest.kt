package expo.modules.tsynapsenative.clipboard

import android.app.KeyguardManager
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Intent
import android.os.Looper
import android.os.PersistableBundle
import android.view.View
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
import org.junit.Assert.assertNotNull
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
private const val CODE = "482913"
private const val DONE = "Copied for your other devices"
private const val HELD = "This looks like a password, a key or a code. Send it to your other devices?"

@RunWith(RobolectricTestRunner::class)
class SendingTest {
  private val services = TestServices()
  private val clipboard = context.getSystemService(ClipboardManager::class.java)
  private var opened: ActivityController<out SendingActivity>? = null
  private val sent: List<ReceivedRequest>
    get() = services.hub.requests.filter { it.path == "/api/v1/clips" }

  @Before
  fun connect() {
    services.current.settings.useHub(services.hub.url)
    services.hub.respond = ::answer
  }

  @After
  fun close() {
    opened?.pause()?.stop()?.destroy()
    services.close()
  }

  private fun answer(request: ReceivedRequest): MockResponse? = when {
    request.path != "/api/v1/clips" -> null
    request.json.getString("text") == CODE && !request.json.getBoolean("sensitive") ->
      TestHub.problem(422).setBody("""{"status":422,"type":"urn:tsynapse:clip-held","detail":"held"}""")
    else -> TestHub.json("""{"id":"1"}""").setResponseCode(201)
  }

  private fun <Window : SendingActivity> open(window: Class<Window>, intent: Intent): SendingActivity {
    val controller = Robolectric.buildActivity(window, intent)
    opened = controller
    controller.create()
    if (!controller.get().isFinishing) controller.start().resume().visible().windowFocusChanged(true)
    return controller.get()
  }

  private fun mark(text: CharSequence?) =
    open(CopyToOthers::class.java, Intent(Intent.ACTION_PROCESS_TEXT).putExtra(Intent.EXTRA_PROCESS_TEXT, text))

  private fun pressTile() = open(SendCopied::class.java, Intent())

  private fun copy(text: String, isSensitive: Boolean = false) {
    val clip = ClipData.newPlainText("", text)
    if (isSensitive) clip.description.extras = PersistableBundle().apply { putBoolean(IS_SENSITIVE, true) }
    clipboard.setPrimaryClip(clip)
  }

  private val SendingActivity.message: String
    get() = findViewById<TextView>(R.id.tsynapse_card_message).text.toString()

  private fun SendingActivity.press(button: Int) = findViewById<View>(button).performClick()

  private fun SendingActivity.says(message: String) {
    val end = System.currentTimeMillis() + PATIENCE
    while (this.message != message) {
      check(System.currentTimeMillis() < end) { "it says ${this.message}, not $message" }
      Thread.sleep(10)
      shadowOf(Looper.getMainLooper()).idle()
    }
  }

  private fun SendingActivity.asks(): Boolean = findViewById<View>(R.id.tsynapse_card_choice).visibility == View.VISIBLE

  @Test
  fun `a marked text goes to the hub as it is, and the window closes by itself`() {
    val window = mark(StringBuilder(" Müllerstraße 12\n"))
    window.says(DONE)
    assertEquals(" Müllerstraße 12\n", sent.single().json.getString("text"))
    assertNotNull(sent.single().idempotencyKey)
    assertFalse(window.isFinishing)
    shadowOf(Looper.getMainLooper()).idleFor(Duration.ofSeconds(3))
    assertTrue(window.isFinishing)
  }

  @Test
  fun `the tile sends what is in the clipboard`() {
    copy("The train leaves at 14:05")
    pressTile().says(DONE)
    assertEquals("The train leaves at 14:05", sent.single().json.getString("text"))
  }

  @Test
  fun `a tile with an empty clipboard sends nothing`() {
    clipboard.clearPrimaryClip()
    pressTile().says("There is no text to send. Copy some first.")
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }

  @Test
  fun `what the hub holds back is sent only after a yes`() {
    val window = mark(CODE)
    window.says(HELD)
    assertTrue(window.asks())
    window.press(R.id.tsynapse_card_yes)
    window.says("$DONE, for 10 minutes")
    assertFalse(window.asks())
    assertEquals(listOf(false, true), sent.map { it.json.getBoolean("sensitive") })
  }

  @Test
  fun `what the phone marks as sensitive does not leave it before a yes`() {
    copy("correct horse battery staple", isSensitive = true)
    val window = pressTile()
    window.says(HELD)
    assertEquals(emptyList<ReceivedRequest>(), sent)
    window.press(R.id.tsynapse_card_no)
    assertTrue(window.isFinishing)
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }

  @Test
  fun `a question that was left is gone, so a later yes cannot send the old text`() {
    copy("correct horse battery staple", isSensitive = true)
    val window = pressTile()
    window.says(HELD)
    opened?.pause()?.stop()
    assertTrue(window.isFinishing)
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }

  @Test
  fun `a text that is on its way arrives when the window is left`() {
    val window = mark("Milk")
    opened?.pause()?.stop()
    window.says(DONE)
    assertTrue(window.isFinishing)
    assertEquals("Milk", sent.single().json.getString("text"))
  }

  @Test
  fun `a text that is too long stays on the phone`() {
    mark("ä".repeat(60_000)).says("This text is too long. Up to 100 KB can be sent, or send it as a file.")
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }

  @Test
  fun `says why the hub did not take it, and that it did not answer`() {
    services.hub.respond = { TestHub.problem(409).setBody("""{"status":409,"detail":"The shared clipboard is off."}""") }
    mark("Milk").says("The shared clipboard is off.")
    services.hub.respond = { MockResponse().setResponseCode(502) }
    mark("Milk").says("The hub did not answer. Nothing is kept for later.")
  }

  @Test
  fun `a locked phone sends nothing`() {
    shadowOf(context.getSystemService(KeyguardManager::class.java)).setIsDeviceLocked(true)
    copy("Milk")
    assertTrue(mark("Milk").isFinishing)
    assertTrue(pressTile().isFinishing)
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }

  @Test
  fun `another way into the window of the marked text does nothing`() {
    assertTrue(open(CopyToOthers::class.java, Intent().putExtra(Intent.EXTRA_PROCESS_TEXT, "Milk")).isFinishing)
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }
}
