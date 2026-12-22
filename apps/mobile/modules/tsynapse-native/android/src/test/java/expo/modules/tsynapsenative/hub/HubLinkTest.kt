package expo.modules.tsynapsenative.hub

import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class HubLinkTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val settings = fixture.settings

  @After
  fun close() = fixture.close()

  private fun send() = runBlocking {
    fixture.link.asDevice(hub.url) { url, deviceId -> mirror(url, deviceId, "{}") }
  }

  private fun paths() = hub.requests.map { it.path.removePrefix("/api/v1/") }

  @Test
  fun `learns the device id once`() {
    send()
    send()
    assertEquals("phone-1", settings.deviceId)
    assertEquals(listOf("me", "devices/phone-1/notifications", "devices/phone-1/notifications"), paths())
  }

  @Test
  fun `learns the new id when the device joined the tailnet again`() {
    send()
    hub.requests.clear()
    hub.deviceId = "phone-2"
    assertEquals(true, send() is HubAnswer.Accepted)
    assertEquals(listOf("devices/phone-1/notifications", "me", "devices/phone-2/notifications"), paths())
    assertEquals("phone-2", settings.deviceId)
  }

  @Test
  fun `does not ask again and again when the hub refuses this device`() {
    send()
    hub.requests.clear()
    hub.respond = { if (it.path.endsWith("/me")) null else TestHub.problem(403) }
    assertEquals(HubAnswer.Refused(403), send())
    assertEquals(listOf("devices/phone-1/notifications", "me"), paths())
  }

  @Test
  fun `passes on why the hub did not say who this is`() {
    hub.respond = { TestHub.problem(401) }
    assertEquals(HubAnswer.Refused(401), send())
    hub.respond = { TestHub.json("""{"hello":"world"}""") }
    assertEquals(HubAnswer.Unreachable, send())
    assertNull(settings.deviceId)
  }

  @Test
  fun `an answer that comes after the hub changed is not remembered`() {
    hub.respond = {
      settings.useHub("http://other.test:7420")
      null
    }
    runBlocking { fixture.link.identify(hub.url) }
    assertNull(settings.deviceId)
  }
}
