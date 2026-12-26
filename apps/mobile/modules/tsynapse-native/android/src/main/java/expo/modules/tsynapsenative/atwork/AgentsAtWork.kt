package expo.modules.tsynapsenative.atwork

import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.timeOnTheWay
import expo.modules.tsynapsenative.push.whatIsLeftOf

internal data class NamedSession(val id: String, val title: String, val computer: String)

internal data class OpenRequest(val kind: String, val tool: String, val askedAt: Long?)

internal data class TaskCount(val done: Int, val total: Int)

internal data class AgentsAtWork(
  val count: Int,
  val waiting: Int = 0,
  val begun: Long = 0,
  val goesOn: Boolean = false,
  val session: NamedSession? = null,
  val request: OpenRequest? = null,
  val tasks: TaskCount? = null,
  val holdsFor: Long = 0,
  val sentAt: Long = 0,
)

internal fun readAgentsAtWork(message: RemoteMessage, now: Long): AgentsAtWork? {
  val data = message.data
  val count = data["atWork"]?.toIntOrNull() ?: return null
  val holdsFor = data["endsIn"]?.toLongOrNull()?.let { whatIsLeftOf(it, message.timeOnTheWay(now)) }
  if (count == 0 || holdsFor == null) return AgentsAtWork(count = 0, sentAt = message.sentTime)
  return AgentsAtWork(
    count = count,
    waiting = data["waiting"]?.toIntOrNull() ?: 0,
    begun = data["begun"]?.toLongOrNull() ?: 0,
    goesOn = data["goesOn"] == "true",
    session = data["sessionId"]?.let { NamedSession(it, data["title"].orEmpty(), data["computer"].orEmpty()) },
    request = data["asks"]?.let { OpenRequest(it, data["tool"].orEmpty(), data["since"]?.toLongOrNull()) },
    tasks = readTasks(data),
    holdsFor = holdsFor,
    sentAt = message.sentTime,
  )
}

private fun readTasks(data: Map<String, String>): TaskCount? {
  val done = data["tasksDone"]?.toIntOrNull() ?: return null
  val total = data["tasksTotal"]?.toIntOrNull()?.takeIf { it > 0 } ?: return null
  return TaskCount(done.coerceIn(0, total), total)
}
