package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val HUB = "http://hub.test:7420"
private const val OTHER = "http://other.test:7420"

@RunWith(RobolectricTestRunner::class)
class ServiceSettingsTest {
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)

  @After
  fun close() = database.close()

  @Test
  fun `starts without a hub and with the connection service on`() {
    assertNull(settings.hubUrl)
    assertNull(settings.deviceId)
    assertTrue(settings.connectionServiceEnabled)
    assertTrue(settings.connectionNoticesEnabled)
    assertEquals(Connection.OK, settings.announcedConnection)
  }

  @Test
  fun `choices survive a restart and a change of hub`() {
    settings.useHub(HUB)
    settings.connectionServiceEnabled = false
    settings.connectionNoticesEnabled = false
    database.close()
    ServiceDatabase(context).use { reopened ->
      val restarted = ServiceSettings(reopened)
      restarted.useHub(OTHER)
      assertEquals(OTHER, restarted.hubUrl)
      assertFalse(restarted.connectionServiceEnabled)
      assertFalse(restarted.connectionNoticesEnabled)
    }
  }

  @Test
  fun `what one hub said is forgotten with the hub`() {
    settings.useHub(HUB)
    settings.rememberDevice(HUB, "phone-1", onTailnet = true)
    settings.rememberPushToken(HUB, "phone-1", "abc", sentAt = 5)
    settings.announcedConnection = Connection.LOST
    settings.useHub(OTHER)
    assertNull(settings.deviceId)
    assertFalse(settings.hubIsOnTailnet)
    assertFalse(settings.hasSentPushToken(HUB, "phone-1", "abc", during = 0L..9L))
    assertEquals(Connection.OK, settings.announcedConnection)
  }

  @Test
  fun `an answer of the previous hub changes nothing`() {
    settings.useHub(HUB)
    settings.useHub(OTHER)
    settings.rememberDevice(HUB, "phone-1", onTailnet = true)
    settings.rememberPushToken(HUB, "phone-1", "abc", sentAt = 5)
    assertNull(settings.deviceId)
    assertFalse(settings.hubIsOnTailnet)
    assertFalse(settings.hasSentPushToken(HUB, "phone-1", "abc", during = 0L..9L))
  }

  @Test
  fun `the push token is replaced only when another hub knew it`() {
    settings.useHub(HUB)
    assertFalse(settings.pushTokenIsOutdated)
    settings.useHub(HUB)
    assertFalse(settings.pushTokenIsOutdated)
    settings.useHub(OTHER)
    assertTrue(settings.pushTokenIsOutdated)
    settings.pushTokenWasRenewed()
    assertFalse(settings.pushTokenIsOutdated)
  }

  @Test
  fun `remembers the messages that were opened last`() {
    val messages = (1..101).map { "message-$it" }
    for (message in messages) assertTrue(settings.rememberOpenedMessage(message))
    database.close()
    ServiceDatabase(context).use { reopened ->
      val restarted = ServiceSettings(reopened)
      for (message in messages.drop(1)) assertFalse(message, restarted.rememberOpenedMessage(message))
      assertTrue(restarted.rememberOpenedMessage(messages.first()))
    }
  }
}
