package expo.modules.tsynapsenative.mocklocation

import org.json.JSONArray
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.time.Instant

private const val DEGREES = 1e-7
private const val DEGREES_OF_BEARING = 0.001
private const val METERS = 0.01

@RunWith(RobolectricTestRunner::class)
class MovementTest {
  private val examples =
    JSONArray(File("../../../../../server/internal/mocklocations/testdata/movement.json").readText()).let { all ->
      List(all.length()) { all.getJSONObject(it) }
    }

  private fun movementOf(example: JSONObject): Movement {
    val points = example.getJSONArray("points")
    return Movement(
      points = List(points.length()) { points.getJSONObject(it) }.map { GeoPoint(it.getDouble("latitude"), it.getDouble("longitude")) },
      metersPerSecond = example.getDouble("metersPerSecond"),
      repeat = Repeat.entries.single { it.value == example.getString("repeat") },
      isPaused = example.getBoolean("isPaused"),
      travelled = example.getDouble("travelled"),
      since = Instant.parse(example.getString("since")),
    )
  }

  @Test
  fun `a phone moves as the shared examples say`() {
    for (example in examples) {
      val name = example.getString("name")
      val movement = movementOf(example)
      val got = movement.at(Instant.parse(example.getString("now")))
      val want = example.getJSONObject("position")
      assertEquals(name, example.getDouble("length"), movement.length, METERS)
      assertEquals(name, want.getDouble("latitude"), got.point.latitude, DEGREES)
      assertEquals(name, want.getDouble("longitude"), got.point.longitude, DEGREES)
      assertEquals(name, want.getDouble("bearing"), got.bearing, DEGREES_OF_BEARING)
      assertEquals(name, want.getDouble("travelled"), got.travelled, METERS)
      assertEquals(name, want.getDouble("metersPerSecond"), got.metersPerSecond, 0.0)
      assertEquals(name, want.getBoolean("isAtEnd"), got.isAtEnd)
    }
  }
}
