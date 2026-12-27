package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.goBackTo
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
private const val OTHER = "http://other.test:7420"

@RunWith(RobolectricTestRunner::class)
class QueueOfHubTest {
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val outbox = Outbox(database)

  @Before
  fun connect() {
    settings.useHub(BY_ADDRESS)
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
  fun `the same hub at a new address keeps the queue`() {
    val before = queueId()
    assertTrue(settings.useHub(BY_NAME, before = BY_ADDRESS))
    outbox.add("after the change")
    assertEquals(listOf("for the first hub", "after the change"), outbox.titles())
    assertEquals(before, queueId())
  }

  @Test
  fun `any other address gets only what was shown after the change`() {
    val before = queueId()
    settings.useHub(BY_NAME)
    assertEquals(0, outbox.size)
    outbox.add("for the other hub")
    assertEquals(listOf("for the other hub"), outbox.titles())
    assertNotEquals(before, queueId())
  }

  @Test
  fun `what was shown for another hub in between does not go to the first one`() {
    settings.useHub(OTHER)
    outbox.add("for the other hub")
    settings.useHub(BY_NAME, before = BY_ADDRESS)
    assertEquals(0, outbox.size)
  }

  @Test
  fun `a late answer of the previous hub does not touch what waits for the new one`() {
    val sent = checkNotNull(outbox.nextBatch(mostItems = 100))
    settings.useHub(OTHER)
    outbox.add("for the other hub")
    assertTrue(outbox.settle(sent, sent.items.last().sequence))
    assertEquals(listOf("for the other hub"), outbox.titles())
  }

  @Test
  fun `an update deletes what still waited for a hub to say who it is`() {
    outbox.add("for the new address")
    database.goBackTo(version = 9) { old ->
      old.saveSetting("queue-of-hub", "hub-1")
      old.saveSetting("queue-of-hub-until", "1")
    }
    ServiceDatabase(context).use { updated ->
      assertEquals(listOf("for the new address"), Outbox(updated).titles())
      assertNull(updated.readableDatabase.readSetting("queue-of-hub"))
    }
  }

  @Test
  fun `an update keeps a queue that waited for nobody`() {
    database.goBackTo(version = 9)
    ServiceDatabase(context).use { updated ->
      assertEquals(listOf("for the first hub"), Outbox(updated).titles())
    }
  }
}
