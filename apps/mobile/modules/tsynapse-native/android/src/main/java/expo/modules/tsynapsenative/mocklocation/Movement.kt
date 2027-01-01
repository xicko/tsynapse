package expo.modules.tsynapsenative.mocklocation

import java.time.Duration
import java.time.Instant
import kotlin.math.PI
import kotlin.math.asin
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.min
import kotlin.math.sin
import kotlin.math.sqrt

private const val EARTH_RADIUS = 6_371_008.8
private const val HALF_TURN = 180.0
private const val FULL_TURN = 360.0
private const val NANOS_IN_A_SECOND = 1e9

internal data class GeoPoint(val latitude: Double, val longitude: Double)

internal enum class Repeat(val value: String) {
  ONCE("once"),
  LOOP("loop"),
  BACK_AND_FORTH("back-and-forth"),
}

internal data class Position(
  val point: GeoPoint,
  val bearing: Double,
  val metersPerSecond: Double,
  val travelled: Double,
  val isAtEnd: Boolean,
)

private class Leg(val from: GeoPoint, val to: GeoPoint, val begin: Double, val length: Double) {
  val end = begin + length
  val bearing = bearingOf(from, to)

  fun at(travelled: Double): GeoPoint {
    val part = (travelled - begin) / length
    return GeoPoint(
      latitude = from.latitude + (to.latitude - from.latitude) * part,
      longitude = wrapped(from.longitude + wrapped(to.longitude - from.longitude) * part),
    )
  }
}

internal class Movement(
  private val points: List<GeoPoint>,
  private val metersPerSecond: Double,
  private val repeat: Repeat,
  private val isPaused: Boolean,
  private val travelled: Double,
  private val since: Instant,
) {
  private val legs = legsOf(wayOf(points, repeat))
  val length = legs.lastOrNull()?.end ?: 0.0

  fun at(now: Instant): Position {
    val last = legs.lastOrNull() ?: return Position(points.first(), 0.0, 0.0, 0.0, isAtEnd = true)
    val speed = if (isPaused) 0.0 else metersPerSecond
    val reached = travelled + speed * secondsUntil(now)
    if (repeat == Repeat.ONCE && reached >= length) return Position(last.to, last.bearing, 0.0, length, isAtEnd = true)
    val onTheWay = if (repeat == Repeat.ONCE) reached else reached % length
    val leg = legs.first { onTheWay < it.end }
    return Position(leg.at(onTheWay), leg.bearing, speed, onTheWay, isAtEnd = false)
  }

  private fun secondsUntil(now: Instant): Double =
    Duration.between(since, now).let { it.seconds + it.nano / NANOS_IN_A_SECOND }.coerceAtLeast(0.0)
}

private fun wayOf(points: List<GeoPoint>, repeat: Repeat): List<GeoPoint> = when (repeat) {
  Repeat.ONCE -> points
  Repeat.LOOP -> points + points.first()
  Repeat.BACK_AND_FORTH -> points + points.dropLast(1).asReversed()
}

private fun legsOf(way: List<GeoPoint>): List<Leg> {
  var begin = 0.0
  return way.zipWithNext { from, to -> Leg(from, to, begin, metersBetween(from, to)).also { begin = it.end } }
    .filter { it.length > 0 }
}

private fun metersBetween(from: GeoPoint, to: GeoPoint): Double {
  val latitude = sin(radians(to.latitude - from.latitude) / 2)
  val longitude = sin(radians(to.longitude - from.longitude) / 2)
  val part = latitude * latitude + cos(radians(from.latitude)) * cos(radians(to.latitude)) * longitude * longitude
  return 2 * EARTH_RADIUS * asin(min(1.0, sqrt(part)))
}

private fun bearingOf(from: GeoPoint, to: GeoPoint): Double {
  val turn = radians(to.longitude - from.longitude)
  val east = sin(turn) * cos(radians(to.latitude))
  val north = cos(radians(from.latitude)) * sin(radians(to.latitude)) -
    sin(radians(from.latitude)) * cos(radians(to.latitude)) * cos(turn)
  return (atan2(east, north) * HALF_TURN / PI + FULL_TURN) % FULL_TURN
}

private fun wrapped(longitude: Double): Double = when {
  longitude > HALF_TURN -> longitude - FULL_TURN
  longitude < -HALF_TURN -> longitude + FULL_TURN
  else -> longitude
}

private fun radians(degrees: Double): Double = degrees * PI / HALF_TURN
