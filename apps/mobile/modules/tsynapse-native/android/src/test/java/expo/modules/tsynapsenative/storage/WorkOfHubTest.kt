package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.Direction
import expo.modules.tsynapsenative.transfers.Transfer
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val BY_ADDRESS = "http://100.64.0.1:7420"
private const val BY_NAME = "http://hub.example.ts.net:7420"
private const val OTHER = "http://other.test:7420"

@RunWith(RobolectricTestRunner::class)
class WorkOfHubTest {
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val table = TransferTable(database)

  @Before
  fun connect() {
    settings.useHub(BY_ADDRESS)
    saysWhoItIs(BY_ADDRESS, "hub-1")
    write(BY_ADDRESS, "first" to "run it again")
    table.add(Transfer("upload-1", Direction.UPLOAD, BY_ADDRESS, "video.mp4", 10, 100))
    table.add(Transfer("upload-2", Direction.UPLOAD, OTHER, "other.mp4", 10, 100))
  }

  @After
  fun close() = database.close()

  private fun saysWhoItIs(hubUrl: String, hubId: String?) =
    settings.rememberDevice(hubUrl, "phone-1", onTailnet = true, hubId = hubId)

  private fun write(hubUrl: String, vararg answers: Pair<String, String>) =
    settings.rememberListing(hubUrl, SettingName.BUBBLE_ANSWERS, JSONObject(answers.toMap()).toString())

  private fun answers(): Map<String, String> {
    val saved = JSONObject(settings.listing(SettingName.BUBBLE_ANSWERS) ?: "{}")
    return saved.keys().asSequence().associateWith(saved::getString)
  }

  private fun transfersOf(hubUrl: String) = table.ofHub(hubUrl).map { it.id }

  @Test
  fun `the same hub at a new address keeps its answers and transfers`() {
    settings.useHub(BY_NAME, before = BY_ADDRESS)
    assertEquals(mapOf("first" to "run it again"), answers())
    assertEquals(listOf("upload-1"), transfersOf(BY_NAME))
    assertEquals(listOf("upload-2"), transfersOf(OTHER))
  }

  @Test
  fun `a hub that only claims to be the same one gets nothing`() {
    settings.useHub(BY_NAME)
    saysWhoItIs(BY_NAME, "hub-1")
    assertTrue(answers().isEmpty())
    assertEquals(listOf("upload-1"), transfersOf(BY_ADDRESS))
  }

  private val choices = listOf(
    SettingName.WAKE_TILE,
    SettingName.COMMAND_TILE,
    SettingName.TRUSTED_APPS,
    SettingName.SCREENSHOTS,
    SettingName.ANSWERS_FROM_ELSEWHERE,
    SettingName.TELLS_USE,
  )

  private fun chosen() = choices.associateWith(settings::listing)

  @Test
  fun `a new address of the same hub turns nothing off, and any other address does`() {
    choices.forEach { settings.rememberListing(BY_ADDRESS, it, "chosen") }
    settings.useHub(BY_NAME, before = BY_ADDRESS)
    assertEquals(choices.associateWith { "chosen" }, chosen())
    settings.useHub(BY_ADDRESS)
    saysWhoItIs(BY_ADDRESS, "hub-1")
    assertEquals(choices.associateWith { null }, chosen())
  }

  @Test
  fun `after another hub the first one finds its transfers at any address, and gets no answer of the other`() {
    settings.useHub(OTHER)
    write(OTHER, "second" to "for the other hub")
    settings.useHub(BY_NAME, before = BY_ADDRESS)
    assertTrue(answers().isEmpty())
    assertEquals(listOf("upload-1"), transfersOf(BY_NAME))
  }
}
