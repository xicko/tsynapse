package expo.modules.tsynapsenative.widgets

import expo.modules.tsynapsenative.hub.readTimestamp
import org.json.JSONException
import org.json.JSONObject
import java.util.concurrent.TimeUnit

private const val LOW_LEVEL = 30
internal const val RUNNING = "running"
private val freshFor = TimeUnit.HOURS.toMillis(6)

internal data class Charge(val level: Int, val charging: Boolean, val holding: Boolean, val measuredAt: Long) {
  fun isOld(now: Long): Boolean = now - measuredAt >= freshFor

  fun isLow(now: Long): Boolean = level <= LOW_LEVEL && !isOld(now)
}

internal data class DeviceLine(
  val id: String,
  val name: String,
  val online: Boolean,
  val lastSeenAt: Long?,
  val charge: Charge?,
  val character: String? = null,
)

internal data class AgentLine(
  val sessionId: String,
  val title: String,
  val computer: String,
  val since: Long,
  val waits: Boolean,
)

internal data class RequestLine(
  val id: String,
  val sessionId: String,
  val tool: String,
  val kind: String,
  val askedAt: Long,
  val expiresAt: Long,
)

internal data class CommandLine(
  val id: String,
  val name: String,
  val asksFirst: Boolean,
  val status: String,
  val ranAt: Long?,
) {
  val isRunning: Boolean
    get() = status == RUNNING
}

internal fun Listing.commands(): List<CommandLine> = items
  .mapNotNull { orNull { readCommand(it) } }
  .sortedWith(compareBy(String.CASE_INSENSITIVE_ORDER) { it.name })

internal fun Listing.withRunning(id: String, since: String): Listing = copy(
  items = items.map {
    if (it.optString("id") == id) JSONObject(it.toString()).put(STATUS, RUNNING).put(RAN_AT, since) else it
  },
)

internal fun Listing.devices(): List<DeviceLine> = items
  .filterNot { it.optBoolean("current") }
  .mapNotNull { orNull { readDevice(it) } }
  .sortedWith(
    compareByDescending<DeviceLine> { it.online }
      .thenByDescending { it.online && it.charge != null }
      .thenByDescending { if (it.online) 0 else it.lastSeenAt ?: 0 }
      .thenBy(String.CASE_INSENSITIVE_ORDER) { it.name },
  )

internal fun Listing.agents(): List<AgentLine> = items.mapNotNull { orNull { readAgent(it) } }

internal fun Listing.requests(now: Long): List<RequestLine> = items
  .mapNotNull { orNull { readRequest(it) } }
  .filter { it.expiresAt > now }
  .sortedBy { it.expiresAt }

private fun readCommand(command: JSONObject) = CommandLine(
  id = command.getString("id"),
  name = command.getString("name"),
  asksFirst = command.optBoolean(ASKS_FIRST),
  status = command.optString(STATUS),
  ranAt = readTimestamp(command.optString(RAN_AT)),
)

private fun readDevice(device: JSONObject) = DeviceLine(
  id = device.getString("id"),
  name = device.getString("displayName"),
  online = device.getBoolean("online"),
  lastSeenAt = readTimestamp(device.optString("lastSeenAt")),
  charge = device.optJSONObject("battery")?.let(::readCharge),
  character = device.optString(CHARACTER).takeIf(String::isNotEmpty),
)

private fun readCharge(battery: JSONObject): Charge? {
  val measuredAt = readTimestamp(battery.getString("measuredAt")) ?: return null
  return Charge(battery.getInt("level"), battery.getBoolean("charging"), battery.optBoolean("holding"), measuredAt)
}

private fun readAgent(agent: JSONObject): AgentLine? {
  val since = readTimestamp(agent.getString("since")) ?: return null
  return AgentLine(
    sessionId = agent.getString("sessionId"),
    title = agent.getString("title"),
    computer = agent.getString("computer"),
    since = since,
    waits = agent.getBoolean(WAITS),
  )
}

private fun readRequest(request: JSONObject): RequestLine? {
  val askedAt = readTimestamp(request.getString("createdAt")) ?: return null
  val expiresAt = readTimestamp(request.getString("expiresAt")) ?: return null
  return RequestLine(
    id = request.getString("id"),
    sessionId = request.getString("sessionId"),
    tool = request.getString("tool"),
    kind = request.optString("kind"),
    askedAt = askedAt,
    expiresAt = expiresAt,
  )
}

private fun <Line> orNull(read: () -> Line): Line? = try {
  read()
} catch (_: JSONException) {
  null
}
