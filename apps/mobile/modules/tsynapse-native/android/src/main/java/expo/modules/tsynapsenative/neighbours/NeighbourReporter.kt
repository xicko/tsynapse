package expo.modules.tsynapsenative.neighbours

import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootAnswer
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.storage.ServiceSettings
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.TimeUnit

private const val DIRECT = "direct"
private val betweenLooks = TimeUnit.HOURS.toMillis(1)

private data class Sought(val deviceId: String, val address: String, val endpoints: List<String>)

internal class NeighbourReporter(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val root: RootAccess,
  private val networks: () -> List<LocalNetwork>,
  private val now: () -> Long = System::currentTimeMillis,
) {
  suspend fun report() {
    val hubUrl = settings.hubUrl ?: return
    if (!root.isOn || now() - (settings.neighboursLookedAt ?: 0) in 0..<betweenLooks) return
    val networks = networks().ifEmpty { return }
    val sought = hub.soughtComputers(hubUrl)?.let(::readSought) ?: return
    settings.neighboursLookedAt = now()
    val found = sought.mapNotNull { computer -> lookFor(computer, networks) }
    if (found.isEmpty()) return
    val body = JSONObject().put("items", JSONArray(found)).toString()
    val answer = hub.asDevice(hubUrl) { url, deviceId -> reportNeighbours(url, deviceId, body) }
    if (answer is HubAnswer.Refused) logInfo("the hub refused the network cards of the neighbours: ${answer.status}")
  }

  private fun readSought(list: JSONObject): List<Sought> {
    val items = list.optJSONArray("items") ?: return emptyList()
    return List(items.length()) { items.optJSONObject(it) }.filterNotNull().map { computer ->
      val endpoints = computer.optJSONArray("endpoints") ?: JSONArray()
      Sought(
        deviceId = computer.optString("deviceId"),
        address = computer.optString("address"),
        endpoints = List(endpoints.length()) { endpoints.optString(it) },
      )
    }
  }

  private suspend fun lookFor(computer: Sought, networks: List<LocalNetwork>): JSONObject? {
    for (endpoint in computer.endpoints) {
      val address = endpoint.substringBeforeLast(':')
      val port = endpoint.substringAfterLast(':').toIntOrNull() ?: continue
      val network = networks.find { it.holds(address) } ?: continue
      val command = commandFor(computer, address, port, network) ?: continue
      val lines = (root.run(command) as? RootAnswer.Finished)?.lines ?: return null
      if (DIRECT !in lines) continue
      val table = NeighbourTable.read(lines)
      val card = table.cardAt(address) ?: continue
      return JSONObject()
        .put("deviceId", computer.deviceId)
        .put("macAddress", card)
        .put("address", "$address/${network.prefixLength}")
        .putOpt("router", table.routerAt(network.router))
    }
    return null
  }

  private fun commandFor(computer: Sought, address: String, port: Int, network: LocalNetwork): RootCommand? = try {
    RootCommand.lookForCard(computer.address, address, port, network.networkInterface)
  } catch (_: IllegalArgumentException) {
    logInfo("the hub named an address that is none")
    null
  }
}
