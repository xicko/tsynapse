package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.titles
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val BY_ADDRESS = "http://100.64.0.1:7420"
private const val BY_NAME = "http://hub.example.ts.net:7420"

@RunWith(RobolectricTestRunner::class)
class QueueOfHubTest {
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val outbox = Outbox(database)

  @Before
  fun connect() {
    settings.useHub(BY_ADDRESS)
    settings.rememberDevice(BY_ADDRESS, "phone-1", onTailnet = true, hubId = "hub-1")
    outbox.add("for the first hub")
  }

  @After
  fun close() = database.close()

  private fun queueId() = outbox.nextBatch(mostItems = 1)?.queueId

  @Test
  fun `choosing the same address again changes nothing`() {
    assertFalse(settings.useHub(BY_ADDRESS))
    assertEquals(listOf("for the first hub"), outbox.titles())
  }

  @Test
  fun `another spelling of the same hub keeps the queue`() {
    val before = queueId()
    assertTrue(settings.useHub(BY_NAME))
    outbox.add("after the change")
    assertNull("nothing goes to an address that has not said who it is", queueId())
    assertEquals(2, outbox.size)
    settings.rememberDevice(BY_NAME, "phone-1", onTailnet = true, hubId = "hub-1")
    assertEquals(listOf("for the first hub", "after the change"), outbox.titles())
    assertEquals(before, queueId())
  }

  @Test
  fun `another hub gets only what was shown after the change`() {
    val before = queueId()
    settings.useHub("http://other.test:7420")
    outbox.add("for the other hub")
    settings.rememberDevice("http://other.test:7420", "phone-1", onTailnet = false, hubId = "hub-2")
    assertEquals(listOf("for the other hub"), outbox.titles())
    assertNotEquals(before, queueId())
  }

  @Test
  fun `a hub that does not say who it is gets nothing of another one`() {
    settings.useHub("http://other.test:7420")
    settings.rememberDevice("http://other.test:7420", "phone-1", onTailnet = false, hubId = null)
    assertEquals(0, outbox.size)
  }

  @Test
  fun `without the identity of the old hub its queue is deleted at once`() {
    settings.useHub(BY_NAME)
    settings.rememberDevice(BY_NAME, "phone-1", onTailnet = true, hubId = null)
    outbox.add("for the old hub")
    database.writableDatabase.forgetSetting(SettingName.HUB_ID)
    settings.useHub(BY_ADDRESS)
    assertEquals(0, outbox.size)
  }

  @Test
  fun `an address that never answered and the way back lose only what was meant for it`() {
    settings.useHub("http://wrong.test:7420")
    outbox.add("for the wrong address")
    settings.useHub(BY_ADDRESS)
    settings.rememberDevice(BY_ADDRESS, "phone-1", onTailnet = true, hubId = "hub-1")
    assertEquals(listOf("for the first hub"), outbox.titles())
  }

  @Test
  fun `a late answer of the previous hub does not touch what waits for the new one`() {
    val sent = checkNotNull(outbox.nextBatch(mostItems = 100))
    settings.useHub("http://other.test:7420")
    outbox.add("for the other hub")
    settings.rememberDevice("http://other.test:7420", "phone-1", onTailnet = false, hubId = "hub-2")
    assertTrue(outbox.settle(sent, sent.items.last().sequence))
    assertEquals(listOf("for the other hub"), outbox.titles())
  }
}
