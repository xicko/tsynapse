package expo.modules.tsynapsenative.transfers

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import androidx.core.app.NotificationCompat.EXTRA_TEXT
import androidx.core.app.NotificationCompat.EXTRA_TITLE
import expo.modules.tsynapsenative.testing.TestHub.Companion.json
import expo.modules.tsynapsenative.testing.TestHub.Companion.problem
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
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
import org.robolectric.Shadows.shadowOf
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class InboxTest {
  private val test = TransfersFixture(savesIntoFolders = true)
  private val hub = test.hub
  private val content = bytes(1_000)
  private var now = System.currentTimeMillis()
  private var inbox = open()

  @Before
  fun meetTheHub() {
    test.settings.rememberDevice(hub.url, "phone-1", onTailnet = false)
    test.hold()
  }

  @After
  fun close() = test.close()

  private fun open() = Inbox(context, test.settings, test.link, test.transfers) { now }.also { opened ->
    val transfers = test.transfers
    test.scope.launch { opened.follow(transfers.endings) }
  }

  private fun look() = runBlocking { inbox.look() }

  private fun putPhoto(fileId: String = "file-1", name: String = "photo.jpg") =
    hub.putFor("phone-1", fileId, name, "image/jpeg", content)

  @Test
  fun `takes what waits, puts it into the folder and says so`() {
    putPhoto()
    assertTrue(look())
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    assertEquals(listOf<Pair<String, String?>>("file-1" to null), hub.deliveries)
    assertArrayEquals(content, test.folders.shown.getValue("Pictures/tsynapse/photo.jpg").content)
    val taken = checkNotNull(test.find("download-file-1"))
    assertEquals(State.FINISHED, taken.state)
    assertTrue(taken.isForThisPhone)
    assertNull(test.downloaded("download-file-1"))
    assertTrue(look())
    assertEquals(1, hub.calls("GET /api/v1/files").size)
  }

  @Test
  fun `takes nothing while that is off, and what is taken by hand still counts`() {
    test.settings.fetchesFiles = false
    putPhoto()
    assertFalse(inbox.isOpen)
    assertTrue(look())
    assertNull(test.find("download-file-1"))
    val byHand = Transfer(
      id = "download-file-1",
      direction = Direction.DOWNLOAD,
      hubUrl = "",
      name = "photo.jpg",
      size = 1_000,
      startedAt = 0,
      sha256 = hub.waiting.single().getString("sha256"),
      recipient = Recipient("phone-1", ""),
      fileId = "file-1",
      fileName = "photo.jpg",
    )
    runBlocking { test.transfers.download(listOf(byHand)) }
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    assertEquals(listOf<Pair<String, String?>>("file-1" to null), hub.deliveries)
  }

  @Test
  fun `tells the hub later when it was away at the end`() {
    putPhoto()
    hub.before = { if (it.method == "PUT") problem(503) else null }
    look()
    waitUntil("it is here") { test.find("download-file-1")?.state == State.FINISHED }
    runBlocking { test.transfers.engine.cancel(listOf("download-file-1")) }
    waitUntil("the row is gone") { test.find("download-file-1") == null }
    hub.before = { null }
    waitUntil("the hub knows") { look() && hub.deliveries.isNotEmpty() }
    assertNull(test.find("download-file-1"))
    assertEquals(1, test.folders.shown.size)
  }

  @Test
  fun `does not take again what its owner stopped`() {
    test.isMetered = true
    hub.putFor("phone-1", "file-1", "film.mp4", "video/mp4", bytes(5_000))
    look()
    waitUntil("it waits for Wi-Fi") { test.phaseOf("download-file-1") == Phase.WAITING_FOR_WIFI }
    runBlocking { test.transfers.engine.cancel(listOf("download-file-1")) }
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    test.isMetered = false
    assertTrue(look())
    assertNull(test.find("download-file-1"))
    assertEquals(listOf<Pair<String, String?>>("file-1" to "the download was stopped there"), hub.deliveries)
  }

  @Test
  fun `says that the phone is full and tries again hours later`() {
    test.folders.isFull = true
    putPhoto()
    look()
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    assertEquals("there is no space for it", hub.deliveries.single().second)
    assertEquals(Problem.PHONE_FULL, test.find("download-file-1")?.problem)
    test.folders.isFull = false
    look()
    assertEquals(State.STOPPED, test.find("download-file-1")?.state)
    now += TimeUnit.HOURS.toMillis(7)
    look()
    waitUntil("it is here") { "Pictures/tsynapse/photo.jpg" in test.folders.shown }
    waitUntil("the hub knows") { hub.waiting.isEmpty() }
    assertEquals(1, hub.calls("GET /api/v1/files").size)
  }

  private fun putTrip(vararg names: String, count: Int = 3) = names.forEach { name ->
    hub.putFor("phone-1", "id-$name", name, if (name.endsWith("jpg")) "image/jpeg" else "application/pdf", content) {
      put("groupId", "trip-0001").put("groupName", "Trip").put("groupCount", count)
      if (name == "map.pdf") put("folder", "maps")
    }
  }

  private fun told(): List<String> {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    return context.getSystemService(NotificationManager::class.java).activeNotifications.map {
      val shown = it.notification.extras
      "${shown.getCharSequence(EXTRA_TITLE)}: ${shown.getCharSequence(EXTRA_TEXT)}"
    }
  }

  @Test
  fun `what was sent together lands in its folder and is told once, with its last file`() {
    told()
    putTrip("photo.jpg", "map.pdf")
    look()
    waitUntil("the hub knows both") { hub.deliveries.size == 2 }
    waitUntil("it waits for the rest") { test.lateNews.get() > 0 }
    assertEquals(emptyList<String>(), told())
    putTrip("plan.pdf")
    look()
    waitUntil("it is told") { told().isNotEmpty() }
    assertEquals(listOf("Trip: 3 files saved in Pictures/tsynapse, Download/tsynapse/Trip"), told().map(::sorted))
    assertEquals(
      setOf("Pictures/tsynapse/photo.jpg", "Download/tsynapse/Trip/maps/map.pdf", "Download/tsynapse/Trip/plan.pdf"),
      test.folders.shown.keys,
    )
    runBlocking { test.transfers.tellAboutIncompleteGroups() }
    assertEquals(1, told().size)
  }

  private fun sorted(text: String): String {
    val places = text.substringAfter("saved in ").split(", ")
    return text.substringBefore("saved in ") + "saved in " + places.sortedDescending().joinToString(", ")
  }

  @Test
  fun `says ten minutes later how many are missing`() {
    told()
    putTrip("photo.jpg", "map.pdf", count = 40)
    look()
    waitUntil("the hub knows both") { hub.deliveries.size == 2 }
    waitUntil("it waits for the rest") { test.lateNews.get() > 0 }
    runBlocking { repeat(2) { test.transfers.tellAboutIncompleteGroups() } }
    assertEquals(
      listOf("Trip: 2 of 40 files saved in Pictures/tsynapse, Download/tsynapse/Trip"),
      told().map(::sorted),
    )
  }

  @Test
  fun `leaves a paused download alone`() {
    test.isMetered = true
    hub.putFor("phone-1", "file-1", "film.mp4", "video/mp4", bytes(5_000))
    look()
    runBlocking { test.transfers.engine.pause(listOf("download-file-1")) }
    assertTrue(look())
    assertEquals(State.PAUSED, test.find("download-file-1")?.state)
    assertTrue(hub.deliveries.isEmpty())
  }

  @Test
  fun `asks again later when the hub is older or away`() {
    hub.before = { if (it.path.orEmpty().startsWith("/api/v1/waiting-files")) problem(404) else null }
    assertFalse(look())
  }

  @Test
  fun `reads every page and skips what it does not understand`() {
    putPhoto("file-1", "one.jpg")
    putPhoto("file-2", "two.jpg")
    val (first, second) = hub.waiting.toList()
    second.remove("recipientId")
    hub.before = { request ->
      val path = request.path.orEmpty()
      when {
        !path.startsWith("/api/v1/waiting-files") -> null
        "cursor=next" in path -> page("""{"items":[$first]}""")
        else -> page("""{"items":[$second],"nextCursor":"next"}""")
      }
    }
    assertTrue(look())
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    assertEquals("file-1", hub.deliveries.first().first)
    assertNull(test.find("download-file-2"))
  }

  private fun page(body: String) = json(body)

  @Test
  fun `forgets a saved file after a week, or when its owner deleted it`() {
    putPhoto()
    look()
    waitUntil("the hub knows") { hub.deliveries.isNotEmpty() }
    val saved = checkNotNull(test.find("download-file-1"))
    assertFalse(saved.isForgotten(saved.changedAt + TimeUnit.DAYS.toMillis(6), hub.url))
    assertTrue(saved.isForgotten(saved.changedAt + TimeUnit.DAYS.toMillis(8), hub.url))
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertEquals(State.FINISHED, test.find("download-file-1")?.state)
    test.folders.forget("photo.jpg")
    runBlocking { test.transfers.takeOver(emptyList()) }
    assertNull(test.find("download-file-1"))
  }
}
