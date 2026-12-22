package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.testing.Fixture
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class AdbPortTest {
  private val fixture = Fixture()
  private val properties = mutableMapOf("init.svc.adbd" to "running")
  private var access = PortAccess.CLOSED
  private val asked = mutableListOf<Int>()

  private fun look() = AdbPort(fixture.settings, { properties[it].orEmpty() }) {
    asked += it
    access
  }.look()

  @After
  fun close() = fixture.close()

  @Test
  fun `finds ADB on the port that the phone uses`() {
    properties["service.adb.tcp.port"] = "5556"
    access = PortAccess.EVERYWHERE
    assertEquals(SeenPort(5556, PortAccess.EVERYWHERE), look())
    assertEquals(listOf(5556), asked)
  }

  @Test
  fun `takes the usual port, or the one that root found, when Android does not say it`() {
    for (value in listOf("", "0", "-1", "65536", "adb")) {
      properties["service.adb.tcp.port"] = value
      assertEquals(value, SeenPort(5555, PortAccess.CLOSED), look())
    }
    fixture.settings.rememberAdbPort(5557)
    assertEquals(5557, look().number)
  }

  @Test
  fun `a port behind the limit is closed while ADB does not run`() {
    properties["service.adb.tcp.port"] = "5555"
    access = PortAccess.TAILNET
    assertEquals(PortAccess.TAILNET, look().access)
    properties["init.svc.adbd"] = "stopped"
    assertEquals(PortAccess.CLOSED, look().access)
  }

  @Test
  fun `a port that ADB does not use is closed, whoever answers there`() {
    properties["service.adb.tcp.port"] = "0"
    for (found in PortAccess.entries) {
      access = found
      assertEquals(PortAccess.CLOSED, look().access)
    }
  }

  @Test
  fun `an answer counts as open when Android says nothing`() {
    properties.clear()
    for (found in PortAccess.entries) {
      access = found
      assertEquals(found, look().access)
    }
  }
}
