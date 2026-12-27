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
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private class FakeNotice : Notice {
  var isAllowed = true
  val shown = mutableListOf<Connection>()

  override fun mayShow(connection: Connection) = isAllowed

  override fun show(connection: Connection) {
    shown += connection
  }
}

private class FakeRescue : Rescue {
  var starts: () -> Boolean = { false }
  var timesHelped = 0
  var timesAnswered = 0

  override suspend fun hubAnswered(hubUrl: String) {
    timesAnswered++
  }

  override suspend fun start() = starts()

  override fun helped() {
    timesHelped++
  }
}

@RunWith(RobolectricTestRunner::class)
class HubWatchTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val settings = fixture.settings
  private var reconnects = 0
  private val notice = FakeNotice()
  private val announced = notice.shown
  private val rescue = FakeRescue()
  private val watch = watchWith { reconnects++ }

  @After
  fun close() = fixture.close()

  private fun watchWith(reconnect: () -> Unit) = HubWatch(settings, fixture.link, reconnect, notice, rescue)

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
    val watch = watchWith { back() }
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
  fun `starts Tailscale again only after it was asked twice to connect, and says nothing when that helped`() = runTest {
    away()
    rescue.starts = {
      assertEquals(2, reconnects)
      back()
      true
    }
    assertEquals(Connection.OK, watch.check())
    assertEquals(1, rescue.timesHelped)
    assertEquals(1, rescue.timesAnswered)
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `a rescue that did not help is not told as one`() = runTest {
    away()
    rescue.starts = { true }
    assertEquals(Connection.LOST, watch.check())
    assertEquals(0, rescue.timesHelped)
    assertEquals(0, rescue.timesAnswered)
    assertEquals(listOf(Connection.LOST), announced)
  }

  @Test
  fun `an early look reconnects, but only a usual one says that the hub is lost`() = runTest {
    away()
    assertEquals(Connection.LOST, watch.check(isEarly = true))
    assertEquals(2, reconnects)
    assertTrue(announced.isEmpty())
    watch.check()
    back()
    assertEquals(Connection.OK, watch.check(isEarly = true))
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
  fun `says that the hub is lost as soon as notices are switched on`() = runTest {
    settings.connectionNoticesEnabled = false
    away()
    watch.check()
    settings.connectionNoticesEnabled = true
    repeat(2) { watch.check() }
    assertEquals(listOf(Connection.LOST), announced)
  }

  @Test
  fun `says that the hub is lost as soon as Android allows notifications`() = runTest {
    notice.isAllowed = false
    away()
    watch.check()
    assertTrue(announced.isEmpty())
    notice.isAllowed = true
    repeat(2) { watch.check() }
    assertEquals(listOf(Connection.LOST), announced)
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
    val watch = watchWith { settings.useHub("http://other.test:7420") }
    assertNull(watch.check())
    assertTrue(announced.isEmpty())
    assertEquals(Connection.OK, settings.announcedConnection)
  }

  @Test
  fun `says nothing when it was switched off during the check`() = runTest {
    away()
    val watch = watchWith { settings.connectionServiceEnabled = false }
    assertNull(watch.check())
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `looks itself before it believes another computer`() = runTest {
    watch.checkWhatAnotherSaw()
    hub.respond = { TestHub.problem(403) }
    watch.checkWhatAnotherSaw()
    assertTrue(announced.isEmpty())
    away()
    watch.checkWhatAnotherSaw()
    assertEquals(listOf(Connection.AWAY), announced)
  }

  @Test
  fun `what another computer saw stays until the hub answers`() = runTest {
    away()
    watch.check()
    watch.checkWhatAnotherSaw()
    repeat(2) { assertEquals(Connection.LOST, watch.check()) }
    assertEquals(listOf(Connection.LOST, Connection.AWAY), announced)
    back()
    watch.check()
    assertEquals(listOf(Connection.LOST, Connection.AWAY, Connection.OK), announced)
  }

  @Test
  fun `a phone that does not stay connected hears it, too, and looks until it is over`() = runTest {
    settings.connectionServiceEnabled = false
    away()
    repeat(2) { watch.checkWhatAnotherSaw() }
    assertEquals("two outages", listOf(Connection.AWAY, Connection.AWAY), announced)
    back()
    assertEquals(Connection.OK, watch.check())
    assertNull(watch.check())
    assertEquals(Connection.OK, announced.last())
  }

  @Test
  fun `believes nobody when its notices are off or the hub is another one`() = runTest {
    away()
    settings.connectionNoticesEnabled = false
    watch.checkWhatAnotherSaw()
    settings.connectionNoticesEnabled = true
    HubWatch(settings, fixture.link, { settings.useHub("http://other.test:7420") }, notice).checkWhatAnotherSaw()
    assertTrue(announced.isEmpty())
  }

  @Test
  fun `knows whether this phone had lost the hub`() = runTest {
    assertFalse(watch.endsAnOutage())
    away()
    watch.check()
    assertTrue(watch.endsAnOutage())
    watch.checkWhatAnotherSaw()
    assertTrue(watch.endsAnOutage())
    assertFalse(watch.endsAnOutage())
    hub.respond = { TestHub.problem(403) }
    watch.check()
    assertFalse(watch.endsAnOutage())
  }

  @Test
  fun `two checks at the same time reconnect once`() = runTest {
    away()
    val reconnect = {
      reconnects++
      back()
    }
    val watch = watchWith(reconnect)
    assertEquals(List(2) { Connection.OK }, List(2) { async { watch.check() } }.awaitAll())
    assertEquals(1, reconnects)
    assertTrue(announced.isEmpty())
  }
}
