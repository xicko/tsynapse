package expo.modules.tsynapsenative.connection

import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class HubWatchTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val settings = fixture.settings
  private var reconnects = 0
  private val announced = mutableListOf<Connection>()
  private val watch = HubWatch(settings, fixture.link, { reconnects++ }, { announced += it })

  @After
  fun close() = fixture.close()

  private fun away() {
    hub.respond = { MockResponse().setResponseCode(502) }
  }

  private fun back() {
    hub.respond = { null }
  }

  @Test
  fun `is quiet while the hub answers`() = runTest {
    assertEquals(Connection.OK, watch.check())
    assertEquals(1, hub.requests.size)
    assertEquals(0, reconnects)
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `connects Tailscale and looks again`() = runTest {
    away()
    val watch = HubWatch(settings, fixture.link, { back() }, { announced += it })
    assertEquals(Connection.OK, watch.check())
    assertEquals(2, hub.requests.size)
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `says once that the hub is lost and once that it is back`() = runTest {
    away()
    repeat(3) { assertEquals(Connection.LOST, watch.check()) }
    assertEquals(6, reconnects)
    assertEquals(listOf(Connection.LOST), announced)
    back()
    repeat(2) { assertEquals(Connection.OK, watch.check()) }
    assertEquals(listOf(Connection.LOST, Connection.OK), announced)
  }

  @Test
  fun `a hub that refuses this phone is not a lost connection`() = runTest {
    hub.respond = { TestHub.problem(403) }
    repeat(2) { assertEquals(Connection.REFUSED, watch.check()) }
    assertEquals(0, reconnects)
    assertEquals(listOf(Connection.REFUSED), announced)
  }

  @Test
  fun `a hub in trouble is still connected`() = runTest {
    hub.respond = { TestHub.problem(503) }
    assertEquals(Connection.OK, watch.check())
    assertEquals(0, reconnects)
  }

  @Test
  fun `stays silent when its notices are off`() = runTest {
    settings.connectionNoticesEnabled = false
    away()
    assertEquals(Connection.LOST, watch.check())
    assertEquals(2, reconnects)
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `does nothing when it is off or there is no hub`() = runTest {
    settings.connectionServiceEnabled = false
    assertNull(watch.check())
    settings.connectionServiceEnabled = true
    fixture.database.writableDatabase.delete("settings", null, null)
    assertNull(watch.check())
    assertTrue(hub.requests.isEmpty())
  }

  @Test
  fun `says nothing about a hub that is not used any more`() = runTest {
    away()
    val watch = HubWatch(settings, fixture.link, { settings.useHub("http://other.test:7420") }, { announced += it })
    assertNull(watch.check())
    assertTrue(announced.isEmpty())
    assertEquals(Connection.OK, settings.connection)
  }

  @Test
  fun `says nothing when it was switched off during the check`() = runTest {
    away()
    val watch = HubWatch(settings, fixture.link, { settings.connectionServiceEnabled = false }, { announced += it })
    assertNull(watch.check())
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `two checks at the same time reconnect once`() = runTest {
    away()
    val reconnect = {
      reconnects++
      back()
    }
    val watch = HubWatch(settings, fixture.link, reconnect, { announced += it })
    assertEquals(List(2) { Connection.OK }, List(2) { async { watch.check() } }.awaitAll())
    assertEquals(1, reconnects)
    assertTrue(announced.isEmpty())
  }
}
