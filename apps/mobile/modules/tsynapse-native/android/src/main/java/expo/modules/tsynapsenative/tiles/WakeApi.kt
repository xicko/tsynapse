package expo.modules.tsynapsenative.tiles

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.readObject
import expo.modules.tsynapsenative.hub.text
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject

private val nobodyWakes = setOf("no-card", "no-node", "turned-off")
private val neverWaked = setOf("no-card", "turned-off")

internal data class Computer(
  val id: String,
  val name: String,
  val isOn: Boolean,
  val isWaking: Boolean,
  val didNotWake: Boolean,
  val wakeChance: String?,
  val belongsToOther: Boolean,
) {
  val canBeWoken: Boolean
    get() = wakeChance != null && wakeChance !in nobodyWakes

  val suitsTile: Boolean
    get() = wakeChance != null && wakeChance !in neverWaked && !belongsToOther
}

internal class WakeApi(private val calls: HubCalls) {
  suspend fun read(id: String): HubReply<Computer> = calls.ask(listOf("devices", id)) { computerOf(readObject(it)) }

  suspend fun readAll(): HubReply<List<Computer>> = calls.ask(listOf("devices")) { answer ->
    val items = readObject(answer).getJSONArray("items")
    List(items.length()) { computerOf(items.getJSONObject(it)) }
  }

  suspend fun wake(id: String): HubReply<Unit> =
    calls.ask(listOf("devices", id, "wake"), prepare = { post(ByteArray(0).toRequestBody()) }) {}
}

private fun computerOf(device: JSONObject): Computer {
  val isOn = device.getBoolean("online")
  val lastWake = device.optJSONObject("lastWake")
  val isOver = lastWake?.text("finishedAt") != null
  return Computer(
    id = device.getString("id"),
    name = device.getString("displayName"),
    isOn = isOn,
    isWaking = !isOn && lastWake != null && !isOver,
    didNotWake = !isOn && isOver && lastWake?.optBoolean("cameOnline") == false,
    wakeChance = device.optJSONObject("wakeHelp")?.text("chance"),
    belongsToOther = device.optBoolean("belongsToOther"),
  )
}
