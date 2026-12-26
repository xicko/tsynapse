package expo.modules.tsynapsenative.battery

import android.content.Intent
import android.os.BatteryManager
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class BatteryTest {
  private fun state(level: Int, scale: Int = 100, status: Int = BatteryManager.BATTERY_STATUS_DISCHARGING) =
    Intent(Intent.ACTION_BATTERY_CHANGED)
      .putExtra(BatteryManager.EXTRA_LEVEL, level)
      .putExtra(BatteryManager.EXTRA_SCALE, scale)
      .putExtra(BatteryManager.EXTRA_STATUS, status)

  @Test
  fun `reads the level as a percentage`() {
    assertEquals(Battery(83, false, 5), Battery.read(state(83), 5))
    assertEquals(50, Battery.read(state(100, scale = 200), 5)?.level)
    assertEquals(100, Battery.read(state(101), 5)?.level)
    assertEquals(0, Battery.read(state(0), 5)?.level)
  }

  @Test
  fun `a full battery on the charger is charging`() {
    assertEquals(true, Battery.read(state(100, status = BatteryManager.BATTERY_STATUS_FULL), 5)?.charging)
    assertEquals(true, Battery.read(state(40, status = BatteryManager.BATTERY_STATUS_CHARGING), 5)?.charging)
    assertEquals(false, Battery.read(state(40, status = BatteryManager.BATTERY_STATUS_NOT_CHARGING), 5)?.charging)
    assertEquals(false, Battery.read(state(40, status = BatteryManager.BATTERY_STATUS_UNKNOWN), 5)?.charging)
  }

  private fun plugged(level: Int, status: Int) =
    state(level, status = status).putExtra(BatteryManager.EXTRA_PLUGGED, BatteryManager.BATTERY_PLUGGED_USB)

  @Test
  fun `a battery held at a limit has power and is held`() {
    assertEquals(
      Battery(57, true, 5, holding = true),
      Battery.read(plugged(57, BatteryManager.BATTERY_STATUS_NOT_CHARGING), 5),
    )
  }

  @Test
  fun `a battery that charges, is full or has no power is not held`() {
    val others = listOf(
      plugged(57, BatteryManager.BATTERY_STATUS_CHARGING),
      plugged(57, BatteryManager.BATTERY_STATUS_DISCHARGING),
      plugged(100, BatteryManager.BATTERY_STATUS_NOT_CHARGING),
      state(57, status = BatteryManager.BATTERY_STATUS_NOT_CHARGING),
    )
    for (other in others) assertEquals(false, Battery.read(other, 5)?.holding)
  }

  @Test
  fun `a hub that does not know held batteries gets the level without it`() = runBlocking {
    Fixture().use { fixture ->
      fixture.hub.respond = { request ->
        if (request.path.endsWith("/battery") && request.json.has("holding")) TestHub.problem(422) else null
      }
      assertTrue(BatteryReporter(fixture.settings, fixture.link) { Battery(57, true, 5, holding = true) }.report())
      val sent = fixture.hub.requests.filter { it.path.endsWith("/battery") }.map { it.json }
      assertEquals(listOf(true, false), sent.map { it.has("holding") })
      assertEquals(listOf(57, 57), sent.map { it.getInt("level") })
    }
  }

  @Test
  fun `an unknown level is not a measurement`() {
    assertNull(Battery.read(Intent(Intent.ACTION_BATTERY_CHANGED), 5))
    assertNull(Battery.read(state(50, scale = 0), 5))
    assertNull(Battery.read(state(-1), 5))
  }

  @Test
  fun `measures what the system says`() {
    context.sendStickyBroadcast(state(64, status = BatteryManager.BATTERY_STATUS_CHARGING))
    assertEquals(Battery(64, true, 7), Battery.measure(context, 7))
  }

  @Test
  fun `measures again for every report`() = runBlocking {
    Fixture().use { fixture ->
      var level = 50
      val reporter = BatteryReporter(fixture.settings, fixture.link) { Battery(level, false, 1_767_323_045_678) }
      assertTrue(reporter.report())
      level = 49
      assertTrue(reporter.report())
      val levels = fixture.hub.requests.filter { it.path.endsWith("/battery") }.map { it.json.getInt("level") }
      assertEquals(listOf(50, 49), levels)
    }
  }

  @Test
  fun `tries again only when the hub was not reached`() = runBlocking {
    Fixture().use { fixture ->
      val reporter = BatteryReporter(fixture.settings, fixture.link) { Battery(50, false, 1_767_323_045_678) }
      fixture.hub.respond = { TestHub.noContent().setResponseCode(502) }
      assertFalse(reporter.report())
      fixture.hub.respond = { if (it.path.endsWith("/me")) null else TestHub.problem(409) }
      assertTrue(reporter.report())
    }
  }

  @Test
  fun `reports nothing without a hub or a battery`() = runBlocking {
    Fixture().use { fixture ->
      assertTrue(BatteryReporter(fixture.settings, fixture.link) { null }.report())
      fixture.database.writableDatabase.delete("settings", null, null)
      assertTrue(BatteryReporter(fixture.settings, fixture.link) { Battery(50, false, 0) }.report())
      assertTrue(fixture.hub.requests.isEmpty())
    }
  }
}
