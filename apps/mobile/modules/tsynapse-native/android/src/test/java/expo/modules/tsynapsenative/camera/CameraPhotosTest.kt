package expo.modules.tsynapsenative.camera

import android.Manifest.permission.ACCESS_MEDIA_LOCATION
import android.Manifest.permission.READ_MEDIA_IMAGES
import android.Manifest.permission.READ_MEDIA_VIDEO
import android.Manifest.permission.READ_MEDIA_VISUAL_USER_SELECTED
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.shelves.ShelfDelivery
import expo.modules.tsynapsenative.shelves.ShelfSender
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.FakeCamera
import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.transfers.Limits
import expo.modules.tsynapsenative.transfers.Recipient
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.time.Instant
import java.util.concurrent.TimeUnit

private const val SWITCHED_ON = 1_797_000_000_000L
private const val MINUTE = 60_000L
private val attic = Recipient("computer-1", "attic")
private val laptop = Recipient("computer-2", "laptop")

@RunWith(RobolectricTestRunner::class)
class CameraPhotosTest {
  private class FakeWatch : CameraWatch {
    val calls = mutableListOf<String>()

    override fun watchCamera(watching: Boolean) {
      calls += "watch $watching"
    }

    override fun sendPhotos(onlyCharging: Boolean) {
      calls += if (onlyCharging) "send while charging" else "send"
    }

    override fun stopSendingPhotos() {
      calls += "stop"
    }
  }

  private val computer = FakeFileHub(receiverKey = "receiver-key")
  private val hub = FakeFileHub().apply { introduces = computer }
  private val camera = FakeCamera.install()
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database).apply { useHub(hub.url) }
  private var now = SWITCHED_ON
  private var access = PhotoAccess.ALL
  private var isMetered = false
  private var isCharging = true
  private var rollState = 0
  private val watch = FakeWatch()
  private val memory = CameraMemory(database) { now }
  private val photos = photosWith(longestRound = MINUTE)

  init {
    connect(attic, laptop)
  }

  @After
  fun close() {
    hub.close()
    computer.close()
    database.close()
  }

  private fun photosWith(longestRound: Long): CameraPhotos {
    val guard = TailnetGuard({ false }, settings::hubIsOnTailnet)
    val sender = ShelfSender(FileApi(guard, Limits(1_000, 2_000, 1_000, 2_000)), Documents.ofThePhotos(context)) { now }
    return CameraPhotos(
      memory = memory,
      roll = CameraRoll(context.contentResolver),
      delivery = ShelfDelivery(sender, HubLink(HubApi(guard, 2_000), settings)) { isMetered },
      phone = PhoneNow({ access }, { "store $rollState" }, { isMetered }, { isCharging }),
      hubUrl = settings::hubUrl,
      watch = watch,
      longestRound = longestRound,
    )
  }

  private fun pattern(size: Int, seed: Int = 1) = ByteArray(size) { (it * 7 + seed).toByte() }

  private fun connect(vararg connected: Recipient) {
    hub.computers.clear()
    for (one in listOf(attic, laptop)) {
      hub.computers += JSONObject().put("id", one.id).put("connected", one in connected).put("capabilities", JSONArray(listOf("files")))
    }
  }

  private fun choose(
    computer: Recipient = attic,
    folder: String = "Photos/Pocket phone",
    everything: Boolean = false,
    onlyCharging: Boolean = false,
  ) = runBlocking { photos.choose(CameraChoice(computer, folder, everything, onlyCharging)) }

  private fun take(name: String, content: ByteArray = pattern(2_500), at: Long? = now, folder: String = "DCIM/Camera/") {
    rollState += 1
    camera.take(name, content, at, folder, writtenAt = at ?: now)
    now += MINUTE
  }

  private fun send() = runBlocking { photos.sendNew() }

  private fun look(): List<String> {
    watch.calls.clear()
    runBlocking { photos.look() }
    return watch.calls.toList()
  }

  private fun arrived() = computer.uploads.values.filter { it.isComplete }.map { it.name }.sorted()

  private fun introduced() = hub.calls("POST /api/v1/upload-introductions").size

  private fun plan() = runBlocking { photos.state() }["plan"] as Map<*, *>?

  private fun obstacle() = plan()?.get("obstacle") as Map<*, *>?

  @Test
  fun `new photos and videos of the camera arrive as they are, in the chosen folder and with their date`() {
    take("before.jpg")
    now += MINUTE
    choose()
    val takenAt = now
    take("IMG_1.heic")
    take("film.mp4", pattern(3_000, seed = 5))
    take("100.jpg", pattern(700), folder = "DCIM/100ANDRO/")
    take("cut.png", folder = "DCIM/Screenshots/")
    take("chat.jpg", folder = "Pictures/Messenger/")
    assertTrue(send())
    assertEquals(listOf("100.jpg", "IMG_1.heic", "film.mp4"), arrived())
    assertArrayEquals(pattern(2_500), computer.content("IMG_1.heic"))
    assertArrayEquals(pattern(3_000, seed = 5), computer.content("film.mp4"))
    val oldest = computer.shelves.last()
    assertEquals(
      listOf("camera", "Photos/Pocket phone", Instant.ofEpochMilli(takenAt)),
      listOf(oldest["kind"], oldest["folder"], Instant.parse(oldest.getString("takenAt"))),
    )
    assertTrue(camera.opened.all { it.getQueryParameter("requireOriginal") == "1" })
    assertEquals(emptyList<String>(), hub.calls("POST /api/v1/uploads"))
    assertEquals(listOf(3, 0, null), plan()?.let { listOf(it["sent"], it["waiting"], it["obstacle"]) })
  }

  @Test
  fun `everything that is there goes when the owner wants it, and the newest first`() {
    repeat(3) { take("$it.jpg", pattern(100 + it)) }
    choose()
    assertTrue(send())
    assertEquals(emptyList<String>(), arrived())
    choose(everything = true)
    assertTrue(send())
    assertEquals(listOf("0.jpg", "1.jpg", "2.jpg"), arrived())
    assertEquals(listOf("2.jpg", "1.jpg", "0.jpg"), computer.uploads.values.map { it.name })
  }

  @Test
  fun `a photo never goes twice, also after the switch was off and Android counted anew`() {
    choose(everything = true)
    take("one.jpg")
    repeat(2) { assertTrue(send()) }
    runBlocking { photos.turnOff() }
    assertNull(plan())
    assertEquals(listOf("watch false", "stop"), watch.calls.takeLast(2))
    choose(everything = true)
    assertTrue(send())
    val (shot) = camera.shots
    camera.shots.clear()
    camera.take("gone.jpg", ByteArray(0), 0).isPending = true
    camera.take("renamed.jpg", shot.file.readBytes(), shot.takenAt)
    assertTrue(send())
    assertEquals(listOf("one.jpg"), arrived())
    assertEquals(1, introduced())
    assertEquals(listOf(1, 0), plan()?.let { listOf(it["sent"], it["waiting"]) })
  }

  @Test
  fun `another computer gets them, too, and the first one nothing again`() {
    choose()
    take("one.jpg")
    assertTrue(send())
    choose(laptop)
    assertTrue(send())
    choose(attic, folder = "Family")
    assertTrue(send())
    assertEquals(2, introduced())
  }

  @Test
  fun `a photo that is being written is left alone until it is done`() {
    choose()
    take("one.jpg")
    camera.shots.single().isPending = true
    assertTrue(send())
    camera.shots.single().isPending = false
    camera.shots.single().file.setLastModified(now - 2_000)
    assertFalse(send())
    assertEquals(0, introduced())
    now += MINUTE
    assertTrue(send())
    assertEquals(listOf("one.jpg"), arrived())
  }

  @Test
  fun `a computer that is off gets them when it is back`() {
    choose()
    connect()
    take("one.jpg")
    assertTrue(send())
    assertEquals(mapOf("reason" to "computer-away", "waiting" to 1, "detail" to null), obstacle())
    assertEquals(listOf("watch true", "send"), look())
    connect(attic)
    assertTrue(send())
    assertEquals(listOf("one.jpg"), arrived())
    assertNull(obstacle())
  }

  @Test
  fun `says what they wait for, and the work itself has the same conditions`() {
    choose(onlyCharging = true)
    assertEquals(listOf("stop", "watch true", "send while charging"), watch.calls)
    take("one.jpg")
    isCharging = false
    assertEquals("charger", obstacle()?.get("reason"))
    isMetered = true
    assertEquals("wifi", obstacle()?.get("reason"))
    assertTrue(send())
    assertEquals(0, introduced())
    isMetered = false
    choose(onlyCharging = false)
    assertNull(obstacle())
    assertEquals(1, plan()?.get("waiting"))
  }

  @Test
  fun `tells the open page each step, and nothing when a round changed nothing`() {
    choose()
    var told = 0
    val page = CoroutineScope(Dispatchers.Unconfined).launch { photos.changes.collect { told += 1 } }
    assertEquals(1, told)
    connect()
    take("one.jpg")
    assertTrue(send())
    assertEquals(2, told)
    assertTrue(send())
    assertEquals(2, told)
    connect(attic)
    assertTrue(send())
    assertEquals(4, told)
    assertEquals(1 to 0, plan()?.let { it["sent"] to it["waiting"] })
    assertTrue(send())
    assertEquals(4, told)
    page.cancel()
  }

  @Test
  fun `asks for nothing as long as Android knows no new photo`() {
    choose()
    take("one.jpg")
    assertEquals(listOf("watch true", "send"), look())
    assertTrue(send())
    assertEquals(listOf("watch true"), look())
    take("two.jpg")
    assertEquals(listOf("watch true", "send"), look())
    assertTrue(send())
    access = PhotoAccess.SELECTED
    assertEquals(listOf("watch true", "send"), look())
  }

  @Test
  fun `a long round ends by itself and goes on later`() {
    choose()
    take("film.mp4", pattern(5_000))
    computer.before = { request ->
      if (request.getHeader("Upload-Offset") == "3000") TestHub.noContent().setHeadersDelay(1, TimeUnit.SECONDS) else null
    }
    watch.calls.clear()
    assertTrue(runBlocking { photosWith(longestRound = 700).sendNew() })
    assertEquals(listOf("send"), watch.calls)
    computer.before = { null }
    assertTrue(send())
    assertArrayEquals(pattern(5_000), computer.content("film.mp4"))
    assertEquals(listOf(1_000, 1_000, 1_000, 1_000, 1_000), computer.sizesOfChunks.toList())
  }

  @Test
  fun `without access it stays off, and says so when the access goes away later`() {
    access = PhotoAccess.NONE
    assertFalse(choose())
    assertNull(plan())
    access = PhotoAccess.ALL
    choose()
    take("one.jpg")
    access = PhotoAccess.NONE
    assertTrue(send())
    assertEquals("no-access", obstacle()?.get("reason"))
    assertEquals(0, introduced())
    watch.calls.clear()
    access = PhotoAccess.ALL
    assertNull(obstacle())
    assertEquals(listOf("send"), watch.calls)
  }

  @Test
  fun `all photos, some of them, or none`() {
    val all = setOf(READ_MEDIA_IMAGES, READ_MEDIA_VIDEO, ACCESS_MEDIA_LOCATION)
    val some = setOf(READ_MEDIA_VISUAL_USER_SELECTED, ACCESS_MEDIA_LOCATION)
    assertEquals(PhotoAccess.ALL, PhotoAccess.of(all::contains))
    assertEquals(PhotoAccess.SELECTED, PhotoAccess.of(some::contains))
    assertEquals(PhotoAccess.NONE, PhotoAccess.of((all - ACCESS_MEDIA_LOCATION)::contains))
    assertEquals(PhotoAccess.NONE, PhotoAccess.of { false })
  }

  @Test
  fun `the same hub keeps the choice under a new address, another one does not`() {
    choose()
    settings.useHub("http://hub.example.ts.net:7420", before = hub.url)
    assertEquals(attic, memory.plan?.computer)
    settings.useHub("http://other.test:7420")
    assertNull(memory.plan)
  }
}
