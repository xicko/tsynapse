package expo.modules.tsynapsenative.connection

import expo.modules.tsynapsenative.hub.isOnTailnet
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.InetAddress

private const val MOST_COMPUTERS = 3
private const val TIME_TO_ANSWER = 2_000
private val phones = setOf("android", "iOS")
private val addressShape = Regex("^100(\\.[0-9]{1,3}){3}$")

internal data class RescueRecord(
  val lookedAt: Long = 0,
  val inVain: Int = 0,
  val computers: List<String> = emptyList(),
  val readAt: Long = 0,
  val isModule: Boolean = false,
) {
  fun write(): String = JSONObject()
    .put("lookedAt", lookedAt)
    .put("inVain", inVain)
    .put("computers", JSONArray(computers))
    .put("readAt", readAt)
    .put("isModule", isModule)
    .toString()

  companion object {
    fun read(text: String?): RescueRecord = try {
      val saved = JSONObject(text ?: "{}")
      RescueRecord(
        lookedAt = saved.optLong("lookedAt"),
        inVain = saved.optInt("inVain"),
        computers = saved.optJSONArray("computers")?.let { list -> List(list.length()) { list.optString(it) } }.orEmpty(),
        readAt = saved.optLong("readAt"),
        isModule = saved.optBoolean("isModule"),
      )
    } catch (_: JSONException) {
      RescueRecord()
    }
  }
}

internal fun computersIn(devices: JSONObject): List<String> {
  val items = devices.optJSONArray("items") ?: return emptyList()
  return List(items.length()) { items.optJSONObject(it) }.filterNotNull()
    .filter { it.optBoolean("online") && !it.optBoolean("current") && it.optString("os") !in phones }
    .sortedByDescending { it.optBoolean("hostsHub") }
    .mapNotNull(::addressOf)
    .take(MOST_COMPUTERS)
}

private fun addressOf(device: JSONObject): String? {
  val addresses = device.optJSONArray("addresses") ?: return null
  return List(addresses.length()) { addresses.optString(it) }
    .find { addressShape.matches(it) && InetAddress.getByName(it).isOnTailnet }
}

internal suspend fun answersOnTailnet(address: String): Boolean = withContext(Dispatchers.IO) {
  try {
    InetAddress.getByName(address).isReachable(TIME_TO_ANSWER)
  } catch (_: IOException) {
    false
  }
}
