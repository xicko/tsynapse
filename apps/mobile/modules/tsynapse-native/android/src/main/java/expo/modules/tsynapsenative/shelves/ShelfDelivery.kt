package expo.modules.tsynapsenative.shelves

import android.net.Uri
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.transfers.Shelf
import org.json.JSONObject

private const val NODES = "nodes"
private const val FILES = "files"

internal interface ShelfOrder {
  val computer: Recipient
  val isWanted: Boolean
  val quietFor: Long get() = 0

  fun shelfFor(picture: Picture): Shelf

  fun uriOf(picture: Picture): Uri

  fun hasSent(sha256: String): Boolean = false

  fun arrived(picture: Picture, sha256: String)

  fun note(obstacle: Obstacle?)
}

internal class ShelfDelivery(
  private val sender: ShelfSender,
  private val hub: HubLink,
  private val waitsForWifi: (Long) -> Boolean,
) {
  suspend fun deliver(address: String, order: ShelfOrder, waiting: List<Picture>): Boolean {
    if (waiting.isNotEmpty()) obstacleBefore(order, address, waiting)?.let { return stop(order, it, waiting.size) }
    var areAllThere = true
    waiting.forEachIndexed { index, picture ->
      if (!order.isWanted) return false
      when (val result = sender.send(address, order, picture, order.uriOf(picture))) {
        is SendResult.Arrived -> order.arrived(picture, result.sha256)
        SendResult.NotNow -> areAllThere = false
        is SendResult.Stopped -> return stop(order, result, waiting.size - index)
      }
    }
    order.note(null)
    return areAllThere
  }

  private suspend fun obstacleBefore(order: ShelfOrder, address: String, waiting: List<Picture>): SendResult.Stopped? {
    if (waitsForWifi(waiting.sumOf { it.size })) return SendResult.Stopped(Reason.WIFI)
    val nodes = hub.read(address, NODES)?.optJSONArray("items")
      ?: return SendResult.Stopped(Reason.HUB_AWAY, mayPassSoon = true)
    val computer = List(nodes.length(), nodes::optJSONObject).find { it?.optString("id") == order.computer.id }
    return when {
      computer == null -> SendResult.Stopped(Reason.COMPUTER_GONE)
      !computer.optBoolean("connected") -> SendResult.Stopped(Reason.COMPUTER_AWAY)
      !computer.takesFiles -> SendResult.Stopped(Reason.COMPUTER_GONE)
      else -> null
    }
  }

  private val JSONObject.takesFiles: Boolean
    get() = optJSONArray("capabilities")?.let { offered -> (0 until offered.length()).any { offered.optString(it) == FILES } } == true

  private fun stop(order: ShelfOrder, stopped: SendResult.Stopped, waiting: Int): Boolean {
    logInfo("$waiting pictures wait: ${stopped.reason.value}")
    order.note(Obstacle(stopped.reason, waiting, stopped.detail))
    return !stopped.mayPassSoon
  }
}
