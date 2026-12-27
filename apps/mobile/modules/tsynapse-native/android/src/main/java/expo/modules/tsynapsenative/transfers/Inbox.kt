package expo.modules.tsynapsenative.transfers

import android.content.Context
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.json.JSONException
import org.json.JSONObject
import java.util.concurrent.TimeUnit

private const val WAITING = "waiting-files"
private const val MOST_PAGES = 10
private val tryAgainAfter = TimeUnit.HOURS.toMillis(6)

internal class Inbox(
  private val context: Context,
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val transfers: Transfers,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private class Waiting(val file: Transfer, val fileId: String, val problem: String?) {
    val isOffered: Boolean
      get() = file.way == Way.DIRECT
  }

  private val turn = Mutex()
  private val olderHub = JSONObject()

  val isOpen: Boolean
    get() = transfers.savesIntoFolders && settings.fetchesFiles

  suspend fun look(): Boolean = turn.withLock {
    val hubUrl = settings.hubUrl ?: return true
    var cursor: String? = null
    repeat(MOST_PAGES) {
      val page = readPage(hubUrl, cursor) ?: return false
      if (!waitingIn(page).all { settle(hubUrl, it) }) return false
      cursor = page.optString("nextCursor").ifEmpty {
        transfers.tryAgainNow()
        return true
      }
    }
    true
  }

  private suspend fun readPage(hubUrl: String, cursor: String?): JSONObject? {
    val place = listOfNotNull(cursor?.let { "cursor" to it }).toMap()
    val page = hub.read(hubUrl, WAITING, place + ("offered" to "true"), whenRefused = olderHub)
    return if (page === olderHub) hub.read(hubUrl, WAITING, place) else page
  }

  suspend fun follow(endings: Flow<Ending>) = coroutineScope {
    val due = Channel<Unit>(Channel.CONFLATED)
    launch {
      for (news in due) lookSafely()
    }
    endings.collect { if (concerns(it)) due.trySend(Unit) }
  }

  private suspend fun lookSafely() {
    try {
      look()
    } catch (cancelled: CancellationException) {
      throw cancelled
    } catch (failure: RuntimeException) {
      logFailure("looking for files that wait", failure)
    }
  }

  private fun concerns(ending: Ending): Boolean {
    val transfer = ending.transfer
    val fileId = transfer.fileId?.takeIf { transfer.isForThisPhone } ?: return false
    if (ending.outcome == Outcome.DOWNLOADED) settings.rememberTakenFile(fileId)
    if (ending.outcome == Outcome.DROPPED && transfer.savedUri == null) settings.rememberDeclinedFile(fileId)
    return true
  }

  private suspend fun settle(hubUrl: String, waiting: Waiting): Boolean {
    val known = transfers.find(waiting.file.id)
    return when {
      waiting.fileId in settings.takenFiles || known?.isHere == true -> report(hubUrl, waiting.fileId, null)

      known == null && waiting.fileId in settings.declinedFiles -> explain(hubUrl, waiting, R.string.tsynapse_file_declined)

      known == null -> fetch(waiting)

      known.state == State.STOPPED && isOpen && waiting.comesAnotherWay(known) -> {
        transfers.goOnAnew(known.id, waiting.file.way)
        true
      }

      known.state == State.STOPPED -> {
        goOnLater(known)
        explain(hubUrl, waiting, reasonOf(known.problem))
      }

      else -> true
    }
  }

  private fun Waiting.comesAnotherWay(stopped: Transfer): Boolean =
    if (isOffered) stopped.problem == Problem.SENDER_GONE else stopped.way == Way.DIRECT

  private val Transfer.isHere: Boolean
    get() = state == State.FINISHED && savedUri != null

  private suspend fun fetch(waiting: Waiting): Boolean {
    if (!isOpen) return true
    logInfo("a file of ${waiting.file.size} bytes waits for this phone")
    transfers.download(listOf(waiting.file))
    return true
  }

  private suspend fun goOnLater(stopped: Transfer) {
    if (isOpen && now() - stopped.changedAt > tryAgainAfter) transfers.engine.goOn(listOf(stopped.id))
  }

  private suspend fun explain(hubUrl: String, waiting: Waiting, reason: Int): Boolean {
    val problem = context.getString(reason)
    return problem == waiting.problem || report(hubUrl, waiting.fileId, problem)
  }

  private suspend fun report(hubUrl: String, fileId: String, problem: String?): Boolean {
    val answer = hub.reportDelivery(hubUrl, fileId, problem)
    if (answer is HubAnswer.Refused) logInfo("the hub refused the report about a file: ${answer.status}")
    return answer != HubAnswer.Unreachable
  }

  private fun reasonOf(problem: Problem?): Int = when (problem) {
    Problem.PHONE_FULL -> R.string.tsynapse_file_no_room
    Problem.DAMAGED -> R.string.tsynapse_file_damaged
    else -> R.string.tsynapse_file_refused
  }

  private fun waitingIn(page: JSONObject): List<Waiting> {
    val items = page.optJSONArray("items") ?: return emptyList()
    return List(items.length()) { items.optJSONObject(it) }.mapNotNull { it?.let(::readWaiting) }
  }

  private fun readWaiting(file: JSONObject): Waiting? = try {
    val fileId = file.getString("id")
    val name = file.getString("name")
    val transfer = Transfer(
      id = downloadIdOf(fileId),
      direction = Direction.DOWNLOAD,
      hubUrl = "",
      name = name,
      size = file.getLong("sizeBytes"),
      startedAt = 0,
      mediaType = file.getString("mediaType"),
      sha256 = file.getString("sha256"),
      recipient = Recipient(file.getString("recipientId"), ""),
      way = if (file.has("offer")) Way.DIRECT else null,
      fileId = fileId,
      fileName = safeFileName(name),
      group = groupOf(file),
      folder = file.optString("folder").ifEmpty { null },
    )
    Waiting(transfer, fileId, file.optString("deliveryProblem").ifEmpty { null })
  } catch (failure: JSONException) {
    logFailure("reading what waits for this phone", failure)
    null
  }

  private fun groupOf(file: JSONObject): SentGroup? {
    val key = file.optString("groupKey").ifEmpty { file.optString("groupId") }.ifEmpty { return null }
    val name = file.optString("groupName").ifEmpty { return null }
    return SentGroup(key, name, count = file.optInt("groupCount", 1))
  }
}

internal fun downloadIdOf(fileId: String) = "download-$fileId"
