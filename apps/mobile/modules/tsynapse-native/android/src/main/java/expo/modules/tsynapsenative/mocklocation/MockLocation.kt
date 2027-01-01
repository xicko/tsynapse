package expo.modules.tsynapsenative.mocklocation

import android.os.SystemClock
import org.json.JSONException
import org.json.JSONObject
import java.time.DateTimeException
import java.time.Duration
import java.time.Instant

private val begins = setOf("asked", "running")

internal class HubClock(
  private val hubTime: Instant,
  private val readAt: Long,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  fun now(): Instant = hubTime.plusMillis(uptime() - readAt)
}

internal class MockLocation(
  val revision: Long,
  val firstRevision: Long?,
  val startedBy: String,
  private val movement: Movement,
  private val endsAt: Instant,
  private val clock: HubClock,
) {
  val millisLeft: Long
    get() = Duration.between(clock.now(), endsAt).toMillis()

  val isOver: Boolean
    get() = millisLeft <= 0

  fun position(): Position = movement.at(clock.now())
}

internal class ToldLocation(val revision: Long, val isStopped: Boolean, val phoneKnows: Boolean, val mock: MockLocation?)

internal fun readToldLocation(document: JSONObject, readAt: Long): ToldLocation? = try {
  val state = document.getString("state")
  val revision = document.getLong("revision")
  ToldLocation(
    revision = revision,
    isStopped = state == "stopped",
    phoneKnows = state != "asked" && document.optLong("phoneRevision") >= revision,
    mock = if (state in begins) readMock(document, revision, readAt).takeUnless { it.isOver } else null,
  )
} catch (_: JSONException) {
  null
} catch (_: DateTimeException) {
  null
}

private fun readMock(document: JSONObject, revision: Long, readAt: Long) = MockLocation(
  revision = revision,
  firstRevision = document.optLong("firstRevision").takeIf { it > 0 },
  startedBy = document.optJSONObject("startedBy")?.optString("name").orEmpty(),
  movement = Movement(
    points = readPoints(document),
    metersPerSecond = document.getDouble("metersPerSecond"),
    repeat = document.getString("repeat").let { said -> Repeat.entries.find { it.value == said } }
      ?: throw JSONException("unknown way to repeat"),
    isPaused = document.optBoolean("isPaused"),
    travelled = document.optDouble("travelled", 0.0),
    since = Instant.parse(document.getString("since")),
  ),
  endsAt = Instant.parse(document.getString("endsAt")),
  clock = HubClock(Instant.parse(document.getString("now")), readAt),
)

private fun readPoints(document: JSONObject): List<GeoPoint> {
  val listed = document.getJSONArray("points")
  if (listed.length() == 0) throw JSONException("no points")
  return List(listed.length()) { listed.getJSONObject(it) }
    .map { GeoPoint(it.getDouble("latitude"), it.getDouble("longitude")) }
}
