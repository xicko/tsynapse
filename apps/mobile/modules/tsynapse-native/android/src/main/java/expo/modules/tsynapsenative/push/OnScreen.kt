package expo.modules.tsynapsenative.push

import expo.modules.tsynapsenative.chat.CHAT_WITH
import expo.modules.tsynapsenative.chat.pageOfChat

internal object OnScreen {
  @Volatile
  var path: String? = null

  fun shows(message: PushedMessage): Boolean =
    path?.let { isToldOnEveryPage(message.data) || it in pagesThatShow(message.data) } ?: false

  private fun isToldOnEveryPage(about: Map<String, String>) = "folder" in about

  private fun pagesThatShow(about: Map<String, String>): List<String> {
    fun one(page: String, key: String) = about[key]?.let { "$page/$it" }
    return when (about["category"]) {
      "agents" -> pagesOfAgent(about, ::one)

      "computers" -> listOfNotNull(one("/devices", "deviceId"))

      "devices" ->
        if (about["shows"] == "security") {
          listOf("/settings/security")
        } else {
          listOfNotNull("/devices", one("/devices", "deviceId"))
        }

      "files" -> listOf("/storage")

      "jobs" -> listOfNotNull("/crons", one("/jobs", "jobId"))

      "morning" -> listOf("/agents/away")

      "note" -> listOf(pageOfChat(about[CHAT_WITH]))

      "notification" -> listOf("/notifications")

      "rules" -> listOfNotNull(one("/rules", "ruleId"))

      else -> emptyList()
    }
  }

  private fun pagesOfAgent(about: Map<String, String>, one: (page: String, key: String) -> String?): List<String> {
    val itsOwn = one("/agents/approvals", "approvalId") ?: one("/agents", "sessionId")
    val pulls = one("/agents/pulls", "projectId")
    return when {
      itsOwn != null -> listOf("/agents", itsOwn)
      pulls != null -> listOfNotNull(pulls, one(pulls, "pullRequest"))
      "tmux" in about -> listOf("/agents")
      else -> emptyList()
    }
  }
}
