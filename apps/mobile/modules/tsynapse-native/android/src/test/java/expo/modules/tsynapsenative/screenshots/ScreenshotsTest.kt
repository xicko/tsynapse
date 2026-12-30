package expo.modules.tsynapsenative.screenshots

import android.net.Uri
import android.provider.DocumentsContract
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.documents.HeldDocuments
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.shelves.ShelfDelivery
import expo.modules.tsynapsenative.shelves.ShelfSender
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.DOCUMENTS
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.transfers.Limits
import expo.modules.tsynapsenative.transfers.Recipient
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.SocketPolicy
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

private const val SWITCHED_ON = 1_797_000_000_000L
private const val FOLDER = "Screenshots"
private val mini = Recipient("computer-1", "Mac mini")

@RunWith(RobolectricTestRunner::class)
class ScreenshotsTest {
  private class FakeWatch : ScreenshotWatch {
    var isOn = false
    var sends = 0

    override fun watchScreenshots(watching: Boolean) {
      isOn = watching
    }

    override fun sendScreenshots() {
      sends += 1
    }
  }

  private val computer = FakeFileHub(receiverKey = "receiver-key")
  private val hub = FakeFileHub().apply { introduces = computer }
  private val provider = FakeDocuments.install()
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database).apply { useHub(hub.url) }
  private var now = SWITCHED_ON
  private val memory = ScreenshotMemory(database) { now }
  private val documents = Documents(context, storedHere = emptySet())
  private val held = HeldDocuments(documents, memory::reads)
  private val watch = FakeWatch()
  private var waitsForWifi = false
  private val guard = TailnetGuard({ false }, settings::hubIsOnTailnet)
  private val screenshots = Screenshots(
    memory = memory,
    folder = ScreenshotFolder(context.contentResolver, DOCUMENTS),
    delivery = ShelfDelivery(
      ShelfSender(FileApi(guard, Limits(1_000, 2_000, 1_000, 2_000)), documents),
      HubLink(HubApi(guard, 2_000), settings),
      waitsForWifi = { waitsForWifi },
    ),
    held = held,
    hubUrl = settings::hubUrl,
    watch = watch,
  )
  private val tree: Uri = provider.storeTree(listOf("$FOLDER/old.png"), pattern(100))

  init {
    connect(true)
  }

  @After
  fun close() {
    hub.close()
    computer.close()
    database.close()
  }

  private fun pattern(size: Int, seed: Int = 1) = ByteArray(size) { (it * 7 + seed).toByte() }

  private fun connect(connected: Boolean, vararg capabilities: String = arrayOf("files")) {
    val offered = JSONArray(capabilities.toList())
    hub.computers.clear()
    hub.computers += JSONObject().put("id", mini.id).put("connected", connected).put("capabilities", offered)
  }

  private fun turnOn(folder: Uri = tree) = runBlocking { screenshots.turnOn(folder, mini) }

  private fun take(name: String, content: ByteArray = pattern(2_500), at: Long = now) {
    provider.storeTree(listOf("$FOLDER/$name"), content)
    provider.stored.getValue("$FOLDER/$name").modifiedAt = at
  }

  private fun send() = runBlocking { screenshots.sendNew() }

  private fun arrived() = computer.uploads.values.filter { it.isComplete }.map { it.name }.sorted()

  private fun obstacle() = runBlocking { screenshots.state() }?.get("obstacle") as Map<*, *>?

  @Test
  fun `only what is new goes to the shelf of the computer, and never to the hub`() {
    assertTrue(turnOn())
    now += 60_000
    take("one.png")
    take("restored.png", at = SWITCHED_ON - 1)
    take(".pending-1797-two.png")
    take("film.mp4")
    assertTrue(send())
    assertEquals(listOf("one.png"), arrived())
    assertArrayEquals(pattern(2_500), computer.content("one.png"))
    val (shelf) = computer.shelves
    assertEquals(listOf("screenshot", "2026-12-11T14:41:00.000Z"), listOf(shelf["kind"], shelf["takenAt"]))
    assertEquals(emptyList<String>(), hub.calls("POST /api/v1/uploads"))
    assertEquals(
      listOf(1, now.toDouble(), null),
      runBlocking { screenshots.state() }?.let { listOf(it["sent"], it["lastSentAt"], it["obstacle"]) },
    )
  }

  @Test
  fun `the same screenshot goes once, and one that was cut to size goes again`() {
    turnOn()
    take("one.png")
    repeat(3) { assertTrue(send()) }
    assertEquals(1, hub.calls("POST /api/v1/upload-introductions").size)
    now += 5_000
    take("one.png", pattern(700, seed = 3))
    assertTrue(send())
    assertEquals(listOf("one.png", "one.png"), arrived())
  }

  @Test
  fun `a file that is still being written waits`() {
    turnOn()
    take("one.png")
    provider.stored.getValue("$FOLDER/one.png").size = 9_000
    assertFalse(send())
    assertEquals(emptyList<String>(), arrived())
    provider.stored.getValue("$FOLDER/one.png").size = 2_500
    assertTrue(send())
    assertEquals(listOf("one.png"), arrived())
  }

  @Test
  fun `a computer that is off gets all of them when it is back`() {
    turnOn()
    connect(false)
    repeat(3) { take("$it.png", pattern(100 + it)) }
    assertTrue(send())
    assertEquals(mapOf("reason" to "computer-away", "waiting" to 3, "detail" to null), obstacle())
    assertEquals(emptyList<String>(), hub.calls("POST"))
    connect(true)
    assertTrue(send())
    assertEquals(listOf("0.png", "1.png", "2.png"), arrived())
    assertNull(obstacle())
  }

  @Test
  fun `a break in the middle goes on where it stopped`() {
    turnOn()
    take("one.png")
    computer.before = { request ->
      if (request.getHeader("Upload-Offset") == "1000") TestHub.noContent().setSocketPolicy(SocketPolicy.DISCONNECT_AT_START) else null
    }
    assertFalse(send())
    assertEquals("computer-away", obstacle()?.get("reason"))
    computer.before = { null }
    assertTrue(send())
    assertEquals(listOf(1_000, 1_000, 500), computer.sizesOfChunks.toList())
    assertArrayEquals(pattern(2_500), computer.content("one.png"))
  }

  @Test
  fun `nothing is sent to a computer or through a hub that does not know the shelf`() {
    turnOn()
    take("one.png")
    computer.knowsShelves = false
    assertTrue(send())
    assertEquals("computer-too-old", obstacle()?.get("reason"))
    assertEquals(0, computer.sizesOfChunks.size)
    hub.before = { request ->
      val body = """{"status":422,"errors":[{"message":"unexpected property","location":"body.shelf"}]}"""
      if (request.path.orEmpty().endsWith("upload-introductions")) TestHub.problem(422).setBody(body) else null
    }
    assertTrue(send())
    assertEquals("hub-too-old", obstacle()?.get("reason"))
  }

  @Test
  fun `says why the computer does not take them`() {
    turnOn()
    take("one.png")
    hub.before = { request ->
      val body = """{"status":503,"detail":"it has no space for this file"}"""
      if (request.path.orEmpty().endsWith("upload-introductions")) TestHub.problem(503).setBody(body) else null
    }
    assertTrue(send())
    assertEquals(mapOf("reason" to "computer-refuses", "waiting" to 1, "detail" to "it has no space for this file"), obstacle())
    hub.before = { null }
    connect(true, "battery")
    assertTrue(send())
    assertEquals("computer-gone", obstacle()?.get("reason"))
    waitsForWifi = true
    assertTrue(send())
    assertEquals("wifi", obstacle()?.get("reason"))
  }

  @Test
  fun `a folder that was closed can be chosen again without losing one`() {
    turnOn()
    provider.isClosed = true
    take("one.png")
    assertTrue(send())
    assertEquals("no-access", obstacle()?.get("reason"))
    assertNull(screenshots.readableFolder)
    provider.isClosed = false
    now += 60_000
    assertTrue(turnOn())
    assertTrue(send())
    assertEquals(listOf("one.png"), arrived())
  }

  @Test
  fun `the access to the folder lasts as long as the switch is on`() {
    turnOn()
    held.giveBackUnused()
    assertEquals(listOf(tree), documents.accessible())
    assertTrue(watch.isOn)
    runBlocking { screenshots.turnOff() }
    assertFalse(watch.isOn)
    assertTrue(documents.accessible().isEmpty())
    assertNull(runBlocking { screenshots.state() })
    take("one.png")
    assertTrue(send())
    assertEquals(emptyList<String>(), hub.calls("POST"))
  }

  @Test
  fun `the access to the folder goes along with the same hub, and not with another one`() {
    turnOn()
    settings.useHub("http://hub.example.ts.net:7420", before = hub.url)
    held.giveBackUnused()
    assertEquals(tree, screenshots.readableFolder)
    settings.useHub("http://other.test:7420")
    held.giveBackUnused()
    assertTrue(documents.accessible().isEmpty())
  }

  @Test
  fun `takes no other folder`() {
    val camera = provider.storeTree(listOf("Camera/one.png"), pattern(100))
    assertFalse(turnOn(camera))
    assertFalse(turnOn(DocumentsContract.buildTreeDocumentUri("cloud.test", FOLDER)))
    assertNull(memory.plan)
    assertTrue(documents.accessible().isEmpty())
  }

  @Test
  fun `another hub ends it`() {
    turnOn()
    settings.useHub("http://hub.other")
    assertNull(memory.plan)
  }

  @Test
  fun `a picture of the camera starts no work`() {
    turnOn()
    watch.sends = 0
    runBlocking { screenshots.look() }
    assertEquals(0, watch.sends)
    take("one.png")
    runBlocking { screenshots.look() }
    assertEquals(1, watch.sends)
  }

  @Test
  fun `the picker opens where the maker of the phone puts them`() {
    val folder = ScreenshotFolder(context.contentResolver)
    val place = { maker: String, there: Set<String> -> DocumentsContract.getDocumentId(folder.usualPlace(maker, there::contains)) }
    assertEquals("primary:DCIM/Screenshots", place("samsung", emptySet()))
    assertEquals("primary:Pictures/Screenshots", place("Google", emptySet()))
    assertEquals("primary:DCIM/Screenshots", place("Xiaomi", setOf("DCIM/Screenshots")))
  }
}
