package expo.modules.tsynapsenative.push

internal object OnScreen {
  @Volatile
  var path: String? = null

  fun shows(message: PushedMessage): Boolean {
    val path = path ?: return false
    val approvalId = message.data["approvalId"]
    if (approvalId != null) return path == "/agents" || path == "/agents/approvals/$approvalId"
    val page = pageOf(message.data["category"]) ?: return false
    return path == page || path.startsWith("$page/")
  }

  private fun pageOf(category: String?): String? = when (category) {
    "agents" -> "/agents"
    "computers" -> "/nodes"
    "devices" -> "/devices"
    "files" -> "/storage"
    "jobs" -> "/crons"
    "note" -> "/message"
    "notification" -> "/notifications"
    else -> null
  }
}
