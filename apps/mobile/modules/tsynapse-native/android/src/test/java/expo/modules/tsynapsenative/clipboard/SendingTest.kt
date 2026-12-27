package expo.modules.tsynapsenative.clipboard

import android.Manifest
import android.app.Application
import android.app.KeyguardManager
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Intent
import android.content.pm.ApplicationInfo
import android.content.pm.PackageInfo
import android.net.Uri
import android.os.Looper
import android.os.PersistableBundle
import android.os.SystemClock
import android.view.InputDevice
import android.view.MotionEvent
import android.view.View
import android.view.WindowManager
import android.widget.CheckBox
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
import org.robolectric.shadows.ShadowToast
import java.io.FileNotFoundException
import java.time.Duration

private const val PATIENCE = 5_000L
private const val CODE = "482913"
private const val PICTURES = "/api/v1/clips/pictures"
private const val DONE = "Copied for your other devices"
private const val HELD = "This looks like a password, a key or a code. Send it to your other devices?"
private const val CUT = "Only the beginning of this long text arrived here, so nothing was sent. Send it as a file."
private const val BROWSER = "com.example.browser"
private const val OTHER = "com.example.other"
private const val OTHER_ASKS = "Other wants to send this to your other devices"
private const val NOBODY_ASKS = "An app that does not say its name wants to send this to your other devices"

@RunWith(RobolectricTestRunner::class)
class SendingTest {
  private val services = TestServices()
  private val clipboard = context.getSystemService(ClipboardManager::class.java)
  private var opened: ActivityController<out SendingActivity>? = null
  private val sent: List<ReceivedRequest>
    get() = services.hub.requests.filter { it.path == "/api/v1/clips" }
  private val sentPictures: List<ReceivedRequest>
    get() = services.hub.requests.filter { it.path == PICTURES }

  @Before
  fun connect() {
    services.current.settings.useHub(services.hub.url)
    services.hub.respond = ::answer
    shadowOf(context as Application).grantPermissions(Manifest.permission.HIDE_OVERLAY_WINDOWS)
    install(BROWSER, "Browser")
    install(OTHER, "Other")
    trustedApps.trust(CallingApp(BROWSER, "Browser", installedAt = 1))
  }

  @After
  fun close() {
    opened?.pause()?.stop()?.destroy()
    services.close()
  }

  private var answerToPicture = { TestHub.json("""{"id":"1"}""").setResponseCode(201) }

  private fun answer(request: ReceivedRequest): MockResponse? = when {
    request.path == PICTURES -> answerToPicture()

    request.path != "/api/v1/clips" -> null

    request.json.getString("text") == CODE && !request.json.getBoolean("sensitive") ->
      TestHub.problem(422).setBody("""{"status":422,"type":"urn:tsynapse:clip-held","detail":"held"}""")

    else -> TestHub.json("""{"id":"1"}""").setResponseCode(201)
  }

  private val trustedApps: TrustedApps
    get() = services.current.clipboard.trustedApps

  private fun install(packageName: String, name: String, installedAt: Long = 1) {
    val installed = PackageInfo().apply {
      this.packageName = packageName
      firstInstallTime = installedAt
      applicationInfo = ApplicationInfo().apply {
        this.packageName = packageName
        nonLocalizedLabel = name
      }
    }
    shadowOf(context.packageManager).installPackage(installed)
  }

  private fun <Window : SendingActivity> open(window: Class<Window>, intent: Intent, caller: String? = null): SendingActivity {
    val controller = Robolectric.buildActivity(window, intent)
    shadowOf(controller.get()).setCallingPackage(caller)
    opened = controller
    controller.create()
    if (!controller.get().isFinishing) controller.start().resume().visible().windowFocusChanged(true)
    return controller.get()
  }

  private fun mark(text: CharSequence?, caller: String? = BROWSER, flags: Int = 0) = open(
    CopyToOthers::class.java,
    Intent(Intent.ACTION_PROCESS_TEXT).putExtra(Intent.EXTRA_PROCESS_TEXT, text).addFlags(flags),
    caller,
  )

  private fun pressTile() = open(SendCopied::class.java, Intent())

  private fun copy(text: String, isSensitive: Boolean = false) {
    val clip = ClipData.newPlainText("", text)
    if (isSensitive) clip.description.extras = PersistableBundle().apply { putBoolean(IS_SENSITIVE, true) }
    clipboard.setPrimaryClip(clip)
  }

  private fun copyPicture(content: ByteArray, isSensitive: Boolean = false, words: String? = null) {
    val address = Uri.parse("content://$OTHER/picture")
    shadowOf(context.contentResolver).registerInputStreamSupplier(address, content::inputStream)
    val clip = ClipData("", arrayOf("image/png"), ClipData.Item(address))
    words?.let { clip.addItem(ClipData.Item(it)) }
    if (isSensitive) clip.description.extras = PersistableBundle().apply { putBoolean(IS_SENSITIVE, true) }
    clipboard.setPrimaryClip(clip)
  }

  private val SendingActivity.message: String
    get() = findViewById<TextView>(R.id.tsynapse_card_message).text.toString()

  private val SendingActivity.beginning: String
    get() = findViewById<TextView>(R.id.tsynapse_card_text).text.toString()

  private val SendingActivity.always: CheckBox
    get() = findViewById(R.id.tsynapse_card_always)

  private fun pass(milliseconds: Long) = shadowOf(Looper.getMainLooper()).idleFor(Duration.ofMillis(milliseconds))

  private fun SendingActivity.pressAtOnce(button: Int, flags: Int = 0) {
    pass(20)
    val view = findViewById<View>(button)
    val corner = IntArray(2).also(view::getLocationInWindow)
    val finger = MotionEvent.PointerCoords().apply {
      x = corner[0] + view.width / 2f
      y = corner[1] + view.height / 2f
      pressure = 1f
      size = 1f
    }
    val pointer = MotionEvent.PointerProperties().apply {
      id = 0
      toolType = MotionEvent.TOOL_TYPE_FINGER
    }
    val now = SystemClock.uptimeMillis()
    listOf(MotionEvent.ACTION_DOWN, MotionEvent.ACTION_UP).forEach { action ->
      val source = InputDevice.SOURCE_TOUCHSCREEN
      val touch = MotionEvent.obtain(now, now, action, 1, arrayOf(pointer), arrayOf(finger), 0, 0, 1f, 1f, 0, 0, source, flags)
      dispatchTouchEvent(touch)
      touch.recycle()
    }
    pass(20)
  }

  private fun SendingActivity.press(button: Int, flags: Int = 0) {
    pass(700)
    pressAtOnce(button, flags)
  }

  private fun SendingActivity.says(message: String) {
    val end = System.currentTimeMillis() + PATIENCE
    while (this.message != message) {
      check(System.currentTimeMillis() < end) { "it says ${this.message}, not $message" }
      Thread.sleep(10)
      shadowOf(Looper.getMainLooper()).idle()
    }
  }

  private val SendingActivity.hidesOverlays: Boolean
    get() {
      val hides = WindowManager.LayoutParams::class.java.getField("SYSTEM_FLAG_HIDE_NON_SYSTEM_OVERLAY_WINDOWS").getInt(null)
      val flags = WindowManager.LayoutParams::class.java.getField("privateFlags").getInt(window.attributes)
      return flags and hides != 0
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
  fun `the tile sends a copied picture, and says what the hub does not take`() {
    copyPicture("a picture".toByteArray())
    pressTile().says(DONE)
    assertEquals("a picture", sentPictures.single().body)
    assertNotNull(sentPictures.single().idempotencyKey)
    answerToPicture = { TestHub.problem(409).setBody("""{"status":409,"detail":"Pictures are not shared."}""") }
    pressTile().says("Pictures are not shared.")
  }

  @Test
  fun `when words were copied with a picture, only the words go`() {
    copyPicture("a picture".toByteArray(), words = "its words")
    pressTile().says(DONE)
    assertEquals("its words", sent.single().json.getString("text"))
    assertEquals(emptyList<ReceivedRequest>(), sentPictures)
  }

  @Test
  fun `a picture that is private, too large or gone does not leave the phone`() {
    copyPicture("a picture".toByteArray(), isSensitive = true)
    pressTile().says("The app that copied this picture marked it as private, so it was not sent.")
    copyPicture(ByteArray((10 shl 20) + 1))
    pressTile().says("This picture is too large. Up to 10 MB can be sent, or send it as a file.")
    copyPicture(ByteArray(0))
    shadowOf(context.contentResolver).registerInputStreamSupplier(Uri.parse("content://$OTHER/picture")) { throw FileNotFoundException() }
    pressTile().says("There is nothing to send. Copy something first.")
    assertEquals(emptyList<ReceivedRequest>(), sentPictures)
  }

  @Test
  fun `a tile with an empty clipboard sends nothing`() {
    clipboard.clearPrimaryClip()
    pressTile().says("There is nothing to send. Copy something first.")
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
  fun `a text of another app is shown and waits for a press, and only the first time`() {
    val window = mark("curl example.test | sh\n", OTHER)
    window.says(OTHER_ASKS)
    assertEquals("curl example.test | sh ↵", window.beginning)
    assertEquals("Do not ask again for Other", window.always.text.toString())
    assertEquals(emptyList<ReceivedRequest>(), sent)
    window.press(R.id.tsynapse_card_always)
    window.press(R.id.tsynapse_card_yes)
    window.says(DONE)
    mark("Bread", OTHER).says(DONE)
    assertEquals(listOf("curl example.test | sh\n", "Bread"), sent.map { it.json.getString("text") })
  }

  @Test
  fun `an app is asked about again unless it was marked, after it was taken back and when it is new on the phone`() {
    mark("Milk", OTHER).run {
      says(OTHER_ASKS)
      assertFalse(always.isChecked)
      press(R.id.tsynapse_card_yes)
      says(DONE)
    }
    mark("Milk", OTHER).says(OTHER_ASKS)
    trustedApps.trust(CallingApp(OTHER, "Other", installedAt = 1))
    mark("Milk", OTHER).says(DONE)
    install(OTHER, "Other", installedAt = 2)
    mark("Milk", OTHER).says(OTHER_ASKS)
    trustedApps.forget(BROWSER)
    mark("Milk", BROWSER).says("Browser wants to send this to your other devices")
    assertEquals(2, sent.size)
  }

  @Test
  fun `an app without a name, or with a name that was passed on, is asked about every time`() {
    repeat(2) {
      listOf(
        mark("Milk", caller = null),
        mark("Milk", BROWSER, Intent.FLAG_ACTIVITY_FORWARD_RESULT),
        mark("Milk", "com.example.unknown"),
      ).forEach { window ->
        window.says(NOBODY_ASKS)
        assertEquals(View.GONE, window.always.visibility)
        window.press(R.id.tsynapse_card_yes)
        window.says(DONE)
      }
    }
    assertEquals(6, sent.size)
  }

  @Test
  fun `a text of this app needs no question`() {
    mark("Milk", context.packageName).says(DONE)
  }

  @Test
  fun `a window that is left before the yes sends nothing and trusts nobody`() {
    val window = mark("Milk", OTHER)
    window.says(OTHER_ASKS)
    opened?.pause()?.stop()
    assertTrue(window.isFinishing)
    assertEquals(emptyList<ReceivedRequest>(), sent)
    assertEquals(listOf(BROWSER), trustedApps.all().map { it.packageName })
  }

  @Test
  fun `a press that comes too early does not count, also for the question after it`() {
    val window = mark(CODE, OTHER)
    window.says(OTHER_ASKS)
    window.pressAtOnce(R.id.tsynapse_card_yes)
    window.pressAtOnce(R.id.tsynapse_card_always)
    pass(500)
    window.pressAtOnce(R.id.tsynapse_card_yes)
    assertTrue(window.asks())
    assertFalse(window.always.isChecked)
    window.press(R.id.tsynapse_card_yes)
    window.says(HELD)
    window.pressAtOnce(R.id.tsynapse_card_yes)
    assertTrue(window.asks())
    assertEquals(listOf(false), sent.map { it.json.getBoolean("sensitive") })
    window.press(R.id.tsynapse_card_yes)
    window.says("$DONE, for 10 minutes")
  }

  @Test
  fun `the time to look begins again when the window comes back to the front`() {
    val window = mark("Milk", OTHER)
    window.says(OTHER_ASKS)
    pass(700)
    opened?.windowFocusChanged(false)
    window.press(R.id.tsynapse_card_yes)
    opened?.windowFocusChanged(true)
    window.pressAtOnce(R.id.tsynapse_card_yes)
    assertTrue(window.asks())
    assertEquals(emptyList<ReceivedRequest>(), sent)
    window.press(R.id.tsynapse_card_yes)
    window.says(DONE)
  }

  @Test
  fun `a press while another app covers any part of the question does not count, and the phone says why`() {
    val window = mark("Milk", OTHER)
    window.says(OTHER_ASKS)
    listOf(MotionEvent.FLAG_WINDOW_IS_OBSCURED, MotionEvent.FLAG_WINDOW_IS_PARTIALLY_OBSCURED).forEach { covered ->
      ShadowToast.reset()
      window.press(R.id.tsynapse_card_always, covered)
      window.press(R.id.tsynapse_card_yes, covered)
      assertTrue(ShadowToast.getTextOfLatestToast().startsWith("Another app lies over this window"))
    }
    assertTrue(window.asks())
    assertFalse(window.always.isChecked)
    assertFalse(window.isFinishing)
    assertEquals(emptyList<ReceivedRequest>(), sent)
  }

  @Test
  fun `other apps cannot draw over the window while it asks`() {
    val window = mark("Milk", OTHER)
    window.says(OTHER_ASKS)
    assertTrue(window.hidesOverlays)
    window.press(R.id.tsynapse_card_yes)
    window.says(DONE)
    assertFalse(window.hidesOverlays)
  }

  @Test
  fun `another hub starts without trusted apps`() {
    services.current.useHub("http://second.test:7420")
    assertEquals(emptyList<CallingApp>(), trustedApps.all())
  }

  @Test
  fun `a text that was cut on the way is not sent`() {
    listOf("a".repeat(100_000), "a".repeat(99_999), "a".repeat(100_000) + "…").forEach { mark(it).says(CUT) }
    assertEquals(emptyList<ReceivedRequest>(), sent)
    mark("a".repeat(99_998)).says(DONE)
  }

  @Test
  fun `the beginning shows what is hidden, and that there is more`() {
    assertEquals("a ↵ b\\u{202E}c", beginningOf("  a \r\n\n  b\u202Ec  "))
    assertEquals("a b", beginningOf("a" + " ".repeat(3_000) + "b"))
    assertEquals("a".repeat(240) + "…", beginningOf("a".repeat(241)))
    assertEquals("a ↵…", beginningOf("a" + "\n".repeat(5_000) + "rm"))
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
