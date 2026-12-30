package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.SwitchState
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class AdbPortReporterTest {
  private val fixture = Fixture()
  private var seen = SeenPort(5555, PortAccess.CLOSED)
  private var wireless: Int? = null
  private var switch: SwitchState? = null
  private var hasRoot = false
  private val call = AdbPortCall(TailnetGuard({ false }, fixture.settings::hubIsOnTailnet), 2_000)
  private val reporter = AdbPortReporter(fixture.settings, fixture.link, call, { seen }, { wireless }, { switch }, { hasRoot })

  @After
  fun close() = fixture.close()

  private fun reported(): List<Any> {
    fixture.hub.requests.clear()
    runBlocking { reporter.report() }
    val request = fixture.hub.requests.last()
    assertEquals("PUT /api/v1/devices/phone-1/adb-port", "${request.method} ${request.path}")
    return listOf(request.json.getInt("port"), request.json.getBoolean("wirelessDebugging"))
  }

  @Test
  fun `reports the port that only the tailnet reaches`() {
    seen = SeenPort(5556, PortAccess.TAILNET)
    wireless = 40_123
    assertEquals(listOf(5556, false), reported())
  }

  @Test
  fun `reports the port of wireless debugging`() {
    wireless = 40_123
    assertEquals(listOf(40_123, true), reported())
  }

  @Test
  fun `says when nothing is open`() {
    assertEquals(listOf(0, false), reported())
  }

  @Test
  fun `leaves out a port that any app could have opened`() {
    seen = SeenPort(5555, PortAccess.EVERYWHERE)
    assertEquals(listOf(0, false), reported())
  }

  @Test
  fun `says that wireless debugging is off, unless another way is open`() {
    switch = SwitchState.OFF
    assertEquals(listOf(0, false), reported())
    assertEquals(true, fixture.hub.requests.last().json.getBoolean("wirelessDebuggingIsOff"))
    assertEquals(false, fixture.hub.requests.last().json.has("wirelessDebuggingMayBeOn"))
    seen = SeenPort(5556, PortAccess.TAILNET)
    assertEquals(listOf(5556, false), reported())
    assertEquals(false, fixture.hub.requests.last().json.has("wirelessDebuggingIsOff"))
  }

  @Test
  fun `does not call it off for certain when Android hides the switch`() {
    switch = SwitchState.UNKNOWN
    assertEquals(listOf(0, false), reported())
    val said = fixture.hub.requests.last().json
    assertEquals(true to true, said.getBoolean("wirelessDebuggingIsOff") to said.getBoolean("wirelessDebuggingMayBeOn"))
    wireless = 40_123
    assertEquals(listOf(40_123, true), reported())
    assertEquals(false, fixture.hub.requests.last().json.has("wirelessDebuggingIsOff"))
  }

  @Test
  fun `says nothing about the switch while the app may open a port with root`() {
    hasRoot = true
    for (read in listOf(SwitchState.OFF, SwitchState.UNKNOWN)) {
      switch = read
      assertEquals(listOf(0, false), reported())
      assertEquals(false, fixture.hub.requests.last().json.has("wirelessDebuggingIsOff"))
    }
  }

  @Test
  fun `looks again soon while wireless debugging is on and its port is not there yet`() = runBlocking {
    assertEquals(true, reporter.report())
    switch = SwitchState.UNKNOWN
    assertEquals(true, reporter.report())
    switch = SwitchState.ON
    assertEquals(false, reporter.report())
    wireless = 40_123
    assertEquals(true, reporter.report())
  }

  @Test
  fun `an old hub that does not know this still hears that nothing is open`() {
    switch = SwitchState.OFF
    fixture.hub.respond = { if (it.path.endsWith("/adb-port") && it.json.has("wirelessDebuggingIsOff")) TestHub.problem(422) else null }
    assertEquals(listOf(0, false), reported())
    assertEquals(false, fixture.hub.requests.last().json.has("wirelessDebuggingIsOff"))
  }

  @Test
  fun `an old hub or one that is away changes nothing`() {
    fixture.hub.respond = { if (it.path.endsWith("/adb-port")) TestHub.problem(404) else null }
    runBlocking { reporter.report() }
    fixture.hub.close()
    runBlocking { reporter.report() }
  }
}
