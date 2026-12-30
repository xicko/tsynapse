package expo.modules.tsynapsenative.screenshots

import android.net.Uri
import expo.modules.tsynapsenative.documents.HeldDocuments
import expo.modules.tsynapsenative.shelves.Obstacle
import expo.modules.tsynapsenative.shelves.Picture
import expo.modules.tsynapsenative.shelves.Reason
import expo.modules.tsynapsenative.shelves.ShelfDelivery
import expo.modules.tsynapsenative.shelves.ShelfOrder
import expo.modules.tsynapsenative.transfers.Recipient
import expo.modules.tsynapsenative.transfers.Shelf
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

private const val KIND = "screenshot"

internal interface ScreenshotWatch {
  fun watchScreenshots(watching: Boolean)

  fun sendScreenshots()
}

internal class Screenshots(
  private val memory: ScreenshotMemory,
  private val folder: ScreenshotFolder,
  private val delivery: ShelfDelivery,
  private val held: HeldDocuments,
  private val hubUrl: () -> String?,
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
      "obstacle" to memory.obstacle?.toMap(),
    )
  }

  suspend fun sendNew(): Boolean = withContext(Dispatchers.IO) {
    turn.withLock {
      val plan = memory.plan ?: return@withLock true
      val address = hubUrl() ?: return@withLock true
      val waiting = waitingFor(plan) ?: return@withLock true
      delivery.deliver(address, Order(plan), waiting)
    }
  }

  private fun waitingFor(plan: ScreenshotPlan): List<Picture>? = try {
    memory.unsent(folder.read(Uri.parse(plan.folder), plan.since)).sortedBy { it.takenAt }
  } catch (_: SecurityException) {
    memory.note(plan, Obstacle(Reason.NO_ACCESS))
    null
  }

  private inner class Order(private val plan: ScreenshotPlan) : ShelfOrder {
    private val tree = Uri.parse(plan.folder)
    override val computer = plan.computer
    override val isWanted get() = memory.plan == plan

    override fun shelfFor(picture: Picture) = Shelf(KIND, picture.takenAt)

    override fun uriOf(picture: Picture) = folder.uriOf(tree, picture)

    override fun arrived(picture: Picture, sha256: String) {
      memory.rememberSent(plan, picture)
    }

    override fun note(obstacle: Obstacle?) = memory.note(plan, obstacle)
  }
}
