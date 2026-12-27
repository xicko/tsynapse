package expo.modules.tsynapsenative.clipboard

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Intent
import android.os.Bundle
import androidx.work.WorkInfo
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.testing.FakeNetworks
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.SocketPolicy
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.io.File
import java.util.concurrent.TimeUnit

private const val OWN = "copied on the phone"
private const val LATEST = "/api/v1/clips/latest?pictures=true"
private val hubTime = TimeUnit.DAYS.toMillis(20_000)

@RunWith(RobolectricTestRunner::class)
class ArrivalsTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val clipboard = context.getSystemService(ClipboardManager::class.java)
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val networks = FakeNetworks()
  private val folder = File(context.cacheDir, "copied")
  private var latest: () -> MockResponse = { clip("1", "Milk") }

  @Before
  fun connect() {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    Robolectric.buildContentProvider(CopiedPictureProvider::class.java).create()
    val settings = services.current.settings
    settings.useHub(services.hub.url)
    settings.rememberDevice(services.hub.url, "phone-1", onTailnet = false)
    services.hub.respond = {
      when (it.path) {
        LATEST -> latest()
        "/api/v1/clips/p1/picture" -> content("image/png", "first")
        "/api/v1/clips/p2/picture" -> content("image/jpeg", "second")
        else -> null
      }
    }
    copyHere()
  }

  @After
  fun close() = services.close()

  private fun clip(
    id: String,
    text: String,
    deviceId: String = "desk",
    minutes: Long = 0,
    sensitive: Boolean = false,
    picture: JSONObject? = null,
  ) = TestHub.json(
    JSONObject()
      .put("id", id)
      .put("deviceId", deviceId)
      .put("deviceName", deviceId)
      .put("text", text)
      .put("sensitive", sensitive)
      .put("copiedAt", timestamp(hubTime - TimeUnit.MINUTES.toMillis(minutes)))
      .putOpt("picture", picture)
      .toString(),
  ).setHeader("Date", "Fri, 04 Oct 2024 00:00:00 GMT")

  private fun picture(id: String, mediaType: String, size: Long) =
    clip(id, "", picture = JSONObject().put("mediaType", mediaType).put("sizeBytes", size))

  private val first = { picture("p1", "image/png", 5) }

  private val second = { picture("p2", "image/jpeg", 6) }

  private fun content(mediaType: String, bytes: String) =
    MockResponse().setHeader("Content-Type", mediaType).setBody(bytes)

  private val copiedPicture: String?
    get() = clipboard.primaryClip?.getItemAt(0)?.uri?.let { address ->
      val bytes = context.contentResolver.openInputStream(address)?.use { it.readBytes().decodeToString() }
      "${clipboard.primaryClipDescription?.getMimeType(0)} $bytes"
    }

  private fun copyHere() = clipboard.setPrimaryClip(ClipData.newPlainText("", OWN))

  private fun tell() = service.onMessageReceived(RemoteMessage(Bundle().apply { putString("nudge", "clipboard") }))

  private fun startLooking() = services.allowToRun(services.active("copy").single())

  private fun nudge() {
    tell()
    startLooking()
    waitUntil("the phone looked for the text") { services.active("copy").isEmpty() }
  }

  private fun missTheHub(answer: MockResponse) {
    latest = { answer }
    tell()
    startLooking()
    waitUntil("the look waits for its next turn") {
      services.active("copy").singleOrNull().let { it?.state == WorkInfo.State.ENQUEUED && it.runAttemptCount == 1 }
    }
    assertEquals(OWN, copied)
  }

  private val noAnswer = MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AFTER_REQUEST)

  private val copied: String
    get() = clipboard.primaryClip?.getItemAt(0)?.text.toString()

  private val asked: Int
    get() = services.hub.requests.count { it.path == LATEST }

  @Test
  fun `a text from another device is put into the clipboard once`() {
    nudge()
    assertEquals("Milk", copied)
    copyHere()
    nudge()
    assertEquals(OWN, copied)
    latest = { clip("2", "Bread") }
    nudge()
    assertEquals("Bread", copied)
  }

  @Test
  fun `leaves alone what is old, sensitive or from this phone`() {
    listOf(
      clip("1", "old", minutes = 10),
      clip("2", "482913", sensitive = true),
      clip("3", "own", deviceId = "phone-1"),
      TestHub.problem(404),
    ).forEach { answer ->
      latest = { answer }
      nudge()
      assertEquals(OWN, copied)
    }
    assertEquals(4, asked)
  }

  @Test
  fun `a newer text takes the place of a look that still waits for the hub`() {
    latest = { TestHub.silence() }
    tell()
    startLooking()
    waitUntil("the first look asked the hub") { asked == 1 }
    latest = { clip("2", "Bread") }
    nudge()
    assertEquals("Bread", copied)
    assertEquals(2, asked)
  }

  @Test
  fun `looks again when the hub was out of reach or not ready yet`() {
    listOf(noAnswer, MockResponse().setResponseCode(502)).forEachIndexed { turn, answer ->
      copyHere()
      missTheHub(answer)
      latest = { clip("$turn", "Milk", minutes = 9) }
      startLooking()
      waitUntil("the text arrived") { copied == "Milk" }
      waitUntil("nothing waits any more") { services.active("copy").isEmpty() }
    }
  }

  @Test
  fun `looks at once when the tailnet comes up after that, and then no more`() {
    missTheHub(noAnswer)
    latest = { clip("1", "Milk", minutes = 9) }
    val waiting = services.active("copy").single().id
    networks.tailnetComesUp()
    waitUntil("a new look took the place of the one that waited") { services.active("copy").single().id != waiting }
    startLooking()
    waitUntil("the text arrived") { copied == "Milk" }
    waitUntil("nothing waits any more") { services.active("copy").isEmpty() }
    services.current.clipboard.arrivals.tailnetCameUp()
    assertTrue(services.active("copy").isEmpty())
  }

  @Test
  fun `a picture arrives on Wi-Fi, and the phone keeps only the one in the clipboard`() {
    networks.onWifi()
    latest = first
    nudge()
    assertEquals("image/png first", copiedPicture)
    latest = second
    nudge()
    assertEquals("image/jpeg second", copiedPicture)
    assertEquals(1, folder.list()?.size)
    latest = { clip("3", "Bread") }
    nudge()
    assertEquals("Bread", copied)
    assertEquals(0, folder.list()?.size)
  }

  @Test
  fun `no picture comes by itself over a network that costs something`() {
    networks.onMobile()
    latest = first
    nudge()
    assertEquals(OWN, copied)
    assertEquals(0, services.hub.requests.count { it.path.endsWith("/picture") })
    networks.onWifi()
    nudge()
    assertEquals("image/png first", copiedPicture)
  }

  @Test
  fun `leaves alone a picture that is too large, unknown or already gone`() {
    networks.onWifi()
    listOf(
      picture("p1", "image/png", (10L shl 20) + 1),
      picture("p1", "image/svg+xml", 5),
      picture("p3", "image/png", 5),
    ).forEach { answer ->
      latest = { answer }
      nudge()
      assertEquals(OWN, copied)
    }
  }

  @Test
  fun `a picture leaves the phone after an hour, and at once when this phone takes no more`() {
    networks.onWifi()
    latest = first
    nudge()
    services.current.clipboard.pictures.dropOld()
    val kept = checkNotNull(folder.listFiles()).single()
    kept.setLastModified(System.currentTimeMillis() - TimeUnit.MINUTES.toMillis(61))
    services.current.clipboard.pictures.dropOld()
    assertEquals(0, folder.list()?.size)
    latest = second
    nudge()
    assertEquals(1, folder.list()?.size)
    services.current.takeCopies(false)
    assertEquals(0, folder.list()?.size)
  }

  @Test
  fun `asks nothing while this phone does not take part`() {
    services.current.takeCopies(false)
    nudge()
    assertEquals(OWN, copied)
    assertEquals(0, asked)
  }

  @Test
  fun `a phone that hears of a copy knows that the clipboard is shared`() {
    val menu = Intent(Intent.ACTION_PROCESS_TEXT).setType("text/plain")
    assertEquals(0, context.packageManager.queryIntentActivities(menu, 0).size)
    nudge()
    assertEquals(1, context.packageManager.queryIntentActivities(menu, 0).size)
  }

  @Test
  fun `says once that it takes part`() {
    nudge()
    val shown = notifications.activeNotifications.single()
    assertEquals("clipboard", shown.tag)
    assertTrue(shown.notification.extras.getString("android.text").orEmpty().startsWith("What you copy on your other devices"))
    notifications.cancelAll()
    latest = { clip("2", "Bread") }
    nudge()
    assertEquals(0, notifications.activeNotifications.size)
  }
}
