package expo.modules.tsynapsenative.device

import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.shadows.ShadowSystemClock
import java.time.Duration

@RunWith(RobolectricTestRunner::class)
class PhoneStateReporterTest {
  private val fixture = Fixture()
  private var state: PhoneState? = PhoneState(freeBytes = 20_000_000_000, totalBytes = 128_000_000_000, uptimeSeconds = 90_061)
  private val reporter = PhoneStateReporter(fixture.settings, fixture.link) { state }

  @After
  fun close() = fixture.close()

  private fun report() = runBlocking { reporter.report() }

  private fun received() = fixture.hub.requests.filter { it.path.endsWith("/phone-state") }

  @Test
  fun `tells the storage and how long the phone runs`() {
    assertTrue(report())
    val request = received().single()
    assertEquals("PUT /api/v1/devices/phone-1/phone-state", "${request.method} ${request.path}")
    assertEquals(20_000_000_000, request.json.getLong("freeBytes"))
    assertEquals(128_000_000_000, request.json.getLong("totalBytes"))
    assertEquals(90_061, request.json.getLong("uptimeSeconds"))
    assertEquals(3, request.json.length())
  }

  @Test
  fun `what cannot be read is not told`() {
    state = null
    assertTrue(report())
    assertTrue(received().isEmpty())
  }

  @Test
  fun `a hub that does not know it is not asked again at once`() {
    fixture.hub.respond = { if (it.path.endsWith("/phone-state")) TestHub.problem(404) else null }
    assertTrue(report())
    fixture.hub.respond = { TestHub.noContent().setResponseCode(502) }
    assertFalse(report())
  }

  @Test
  fun `the time since the start also counts while the phone sleeps`() {
    val before = PhoneState.read(context)?.uptimeSeconds ?: 0
    ShadowSystemClock.simulateDeepSleep(Duration.ofHours(2))
    assertEquals(before + 7_200, PhoneState.read(context)?.uptimeSeconds)
  }
}
