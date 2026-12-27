package expo.modules.tsynapsenative.commands

import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.hub.readObject
import expo.modules.tsynapsenative.hub.text
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject

internal const val COMMAND = "command"

internal data class SavedCommand(
  val id: String,
  val name: String,
  val asksFirst: Boolean,
  val waitsForYes: Boolean,
  val lastStatus: String?,
) {
  val isRunning: Boolean
    get() = lastStatus == "running"
}

internal class CommandApi(private val calls: HubCalls) {
  suspend fun read(id: String): HubReply<SavedCommand> = calls.ask(listOf("jobs", id)) { commandOf(readObject(it)) }

  suspend fun readAll(): HubReply<List<SavedCommand>> = calls.ask(listOf("jobs"), mapOf("limit" to "100")) { answer ->
    val jobs = readObject(answer).getJSONArray("items")
    List(jobs.length(), jobs::getJSONObject).filter { it.text("kind") == COMMAND }.map(::commandOf)
  }

  suspend fun run(id: String): HubReply<Unit> =
    calls.ask(listOf("jobs", id, "runs"), prepare = { post(ByteArray(0).toRequestBody()) }) {}
}

internal fun asksFirst(job: JSONObject): Boolean =
  job.optJSONObject("parameters")?.optJSONObject(COMMAND)?.optBoolean("asksFirst") == true

private fun commandOf(job: JSONObject) = SavedCommand(
  id = job.getString("id"),
  name = job.getString("name"),
  asksFirst = asksFirst(job),
  waitsForYes = job.optBoolean("waitsForYes"),
  lastStatus = job.optJSONObject("lastRun")?.text("status"),
)
