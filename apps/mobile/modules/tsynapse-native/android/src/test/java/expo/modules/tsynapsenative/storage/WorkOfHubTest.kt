package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.Direction
import expo.modules.tsynapsenative.transfers.Transfer
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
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
  fun `the same hub at a new address gets its answers and transfers back`() {
    settings.useHub(BY_NAME)
    assertTrue(answers().isEmpty())
    write(BY_NAME, "second" to "typed since")
    assertTrue(transfersOf(BY_NAME).isEmpty())
    assertTrue(saysWhoItIs(BY_NAME, "hub-1"))
    assertEquals(mapOf("first" to "run it again", "second" to "typed since"), answers())
    assertEquals(listOf("upload-1"), transfersOf(BY_NAME))
    assertEquals(listOf("upload-2"), transfersOf(OTHER))
    assertFalse("it was found already", saysWhoItIs(BY_NAME, "hub-1"))
  }

  @Test
  fun `what was typed since the change stays`() {
    settings.useHub(BY_NAME)
    write(BY_NAME, "first" to "typed since")
    saysWhoItIs(BY_NAME, "hub-1")
    assertEquals(mapOf("first" to "typed since"), answers())
  }

  @Test
  fun `another hub, or one that does not say who it is, gets nothing`() {
    for (hubId in listOf("hub-2", null)) {
      settings.useHub(BY_ADDRESS)
      saysWhoItIs(BY_ADDRESS, "hub-1")
      write(BY_ADDRESS, "first" to "run it again")
      settings.useHub(BY_NAME)
      assertFalse(saysWhoItIs(BY_NAME, hubId))
      assertTrue(answers().isEmpty())
      assertNull(settings.listing(SettingName.ANSWERS_ASIDE))
      assertEquals(listOf("upload-1"), transfersOf(BY_ADDRESS))
    }
  }

  @Test
  fun `a wrong address in between loses nothing`() {
    settings.useHub("http://wrong.test:7420")
    settings.useHub(BY_NAME)
    saysWhoItIs(BY_NAME, "hub-1")
    assertEquals(mapOf("first" to "run it again"), answers())
    assertEquals(listOf("upload-1"), transfersOf(BY_NAME))
  }
}
