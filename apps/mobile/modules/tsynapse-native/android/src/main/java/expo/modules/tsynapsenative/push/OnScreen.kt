package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.chat.CHAT_WITH
import expo.modules.tsynapsenative.chat.pageOfChat

internal object OnScreen {
  @Volatile
  var path: String? = null

  fun shows(message: PushedMessage): Boolean {
    val path = path ?: return false
    val approvalId = message.data["approvalId"]
    if (approvalId != null) return path == "/agents" || path == "/agents/approvals/$approvalId"
    val category = message.data["category"]
    if (category == "note") return path == pageOfChat(message.data[CHAT_WITH])
    if (category == "computers") return path == "/devices/${message.data["deviceId"]}"
    if (category == "jobs" && path == "/jobs/${message.data["jobId"]}") return true
    val page = pageOf(category) ?: return false
    return path == page || path.startsWith("$page/")
  }

  private fun pageOf(category: String?): String? = when (category) {
    "agents" -> "/agents"
    "devices" -> "/devices"
    "files" -> "/storage"
    "jobs" -> "/crons"
    "notification" -> "/notifications"
    else -> null
  }
}
