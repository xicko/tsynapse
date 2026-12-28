package expo.modules.tsynapsenative.screenshots

import android.net.Uri
import expo.modules.tsynapsenative.documents.HeldDocuments
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.transfers.Recipient
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import org.json.JSONObject

private const val NODES = "nodes"
private const val FILES = "files"

internal interface ScreenshotWatch {
  fun watchScreenshots(watching: Boolean)

  fun sendScreenshots()
}

internal class Screenshots(
  private val memory: ScreenshotMemory,
  private val folder: ScreenshotFolder,
  private val sender: ScreenshotSender,
  private val held: HeldDocuments,
  private val hub: HubLink,
  private val hubUrl: () -> String?,
  private val waitsForWifi: (Long) -> Boolean,
  private val watch: ScreenshotWatch,
) {
  private val turn = Mutex()

  val usualPlace: Uri
    get() = folder.usualPlace()

  val readableFolder: Uri?
    get() = memory.plan?.let { Uri.parse(it.folder) }?.takeIf(folder::canBeRead)

  fun start() {
    val isOn = memory.plan != null
    watch.watchScreenshots(isOn)
    if (isOn) watch.sendScreenshots()
  }

  suspend fun look() = withContext(Dispatchers.IO) {
    val plan = memory.plan ?: return@withContext
    watch.watchScreenshots(true)
    val waiting = waitingFor(plan) ?: return@withContext
    if (waiting.isEmpty()) memory.note(plan, null) else watch.sendScreenshots()
  }

  suspend fun turnOn(tree: Uri, computer: Recipient): Boolean = withContext(Dispatchers.IO) {
    if (!folder.isRight(tree) || !held.take(tree)) return@withContext false
    memory.begin(tree.toString(), computer)
    held.putDown(tree)
    start()
    true
  }

  suspend fun turnOff() = withContext(Dispatchers.IO) {
    val used = memory.plan?.let { Uri.parse(it.folder) }
    memory.end()
    watch.watchScreenshots(false)
    used?.let(held::giveBackUnlessUsed)
  }

  suspend fun state(): Map<String, Any?>? = withContext(Dispatchers.IO) {
    val plan = memory.plan ?: return@withContext null
    val sent = memory.sent
    mapOf(
      "folder" to folder.pathOf(Uri.parse(plan.folder)),
      "computer" to mapOf("id" to plan.computer.id, "name" to plan.computer.name),
      "sent" to sent.count,
      "lastSentAt" to sent.lastAt?.toDouble(),
      "obstacle" to memory.obstacle?.let {
        mapOf("reason" to it.reason.value, "waiting" to it.waiting, "detail" to it.detail)
      },
    )
  }

  suspend fun sendNew(): Boolean = withContext(Dispatchers.IO) {
    turn.withLock {
      val plan = memory.plan ?: return@withLock true
      val address = hubUrl() ?: return@withLock true
      sendAll(plan, address)
    }
  }

  private suspend fun sendAll(plan: ScreenshotPlan, address: String): Boolean {
    val waiting = waitingFor(plan) ?: return true
    if (waiting.isNotEmpty()) obstacleBefore(plan, address, waiting)?.let { return stop(plan, it, waiting.size) }
    val tree = Uri.parse(plan.folder)
    var areAllThere = true
    waiting.forEachIndexed { index, screenshot ->
      if (memory.plan != plan) return false
      when (val result = sender.send(address, plan.computer.id, screenshot, folder.uriOf(tree, screenshot))) {
        SendResult.Arrived -> memory.rememberSent(plan, screenshot)
        SendResult.NotNow -> areAllThere = false
        is SendResult.Stopped -> return stop(plan, result, waiting.size - index)
      }
    }
    memory.note(plan, null)
    return areAllThere
  }

  private fun waitingFor(plan: ScreenshotPlan): List<Screenshot>? = try {
    memory.unsent(folder.read(Uri.parse(plan.folder), plan.since)).sortedBy { it.takenAt }
  } catch (_: SecurityException) {
    stop(plan, SendResult.Stopped(Reason.NO_ACCESS), waiting = 0)
    null
  }

  private suspend fun obstacleBefore(plan: ScreenshotPlan, address: String, waiting: List<Screenshot>): SendResult.Stopped? {
    if (waitsForWifi(waiting.sumOf { it.size })) return SendResult.Stopped(Reason.WIFI)
    val nodes = hub.read(address, NODES)?.optJSONArray("items")
      ?: return SendResult.Stopped(Reason.HUB_AWAY, mayPassSoon = true)
    val computer = List(nodes.length(), nodes::optJSONObject).find { it?.optString("id") == plan.computer.id }
    return when {
      computer == null -> SendResult.Stopped(Reason.COMPUTER_GONE)
      !computer.optBoolean("connected") -> SendResult.Stopped(Reason.COMPUTER_AWAY)
      !computer.takesFiles -> SendResult.Stopped(Reason.COMPUTER_GONE)
      else -> null
    }
  }

  private val JSONObject.takesFiles: Boolean
    get() = optJSONArray("capabilities")?.let { offered -> (0 until offered.length()).any { offered.optString(it) == FILES } } == true

  private fun stop(plan: ScreenshotPlan, stopped: SendResult.Stopped, waiting: Int): Boolean {
    logInfo("$waiting screenshots wait: ${stopped.reason.value}")
    memory.note(plan, Obstacle(stopped.reason, waiting, stopped.detail))
    return !stopped.mayPassSoon
  }
}
