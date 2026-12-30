package expo.modules.tsynapsenative.camera

import expo.modules.tsynapsenative.shelves.Obstacle
import expo.modules.tsynapsenative.shelves.Picture
import expo.modules.tsynapsenative.shelves.Reason
import expo.modules.tsynapsenative.shelves.ShelfDelivery
import expo.modules.tsynapsenative.shelves.ShelfOrder
import expo.modules.tsynapsenative.transfers.Shelf
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.onSubscription
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

private const val KIND = "camera"
private const val UNTIL_A_FILE_IS_WRITTEN = 10_000L
private const val LONGEST_ROUND = 8 * 60_000L

internal interface CameraWatch {
  fun watchCamera(watching: Boolean)

  fun sendPhotos(onlyCharging: Boolean)

  fun stopSendingPhotos()
}

internal class PhoneNow(
  val access: () -> PhotoAccess,
  val rollState: () -> String?,
  val isMetered: () -> Boolean,
  val isCharging: () -> Boolean,
)

internal class CameraPhotos(
  private val memory: CameraMemory,
  private val roll: CameraRoll,
  private val delivery: ShelfDelivery,
  private val phone: PhoneNow,
  private val hubUrl: () -> String?,
  private val watch: CameraWatch,
  private val longestRound: Long = LONGEST_ROUND,
) {
  private val turn = Mutex()
  private val news = MutableSharedFlow<Unit>(extraBufferCapacity = 1, onBufferOverflow = BufferOverflow.DROP_OLDEST)

  val changes: Flow<Unit> = news.onSubscription { emit(Unit) }

  fun phoneChanged() {
    news.tryEmit(Unit)
  }

  fun start() {
    val plan = memory.plan
    watch.watchCamera(plan != null)
    if (plan != null) watch.sendPhotos(plan.choice.onlyCharging)
  }

  suspend fun look() = withContext(Dispatchers.IO) {
    val plan = memory.plan ?: return@withContext
    watch.watchCamera(true)
    if (memory.obstacle == null && memory.seen != null && memory.seen == seenNow()) return@withContext
    watch.sendPhotos(plan.choice.onlyCharging)
  }

  suspend fun choose(choice: CameraChoice): Boolean = withContext(Dispatchers.IO) {
    if (memory.plan == null && phone.access() == PhotoAccess.NONE) return@withContext false
    memory.choose(choice)
    watch.stopSendingPhotos()
    start()
    true
  }

  suspend fun turnOff() = withContext(Dispatchers.IO) {
    memory.end()
    watch.watchCamera(false)
    watch.stopSendingPhotos()
  }

  suspend fun state(): Map<String, Any?> = withContext(Dispatchers.IO) {
    val access = phone.access()
    mapOf("access" to access.value, "plan" to memory.plan?.let { describe(it, access) })
  }

  suspend fun sendNew(): Boolean = withContext(Dispatchers.IO) {
    turn.withLock {
      val plan = memory.plan ?: return@withLock true
      val address = hubUrl() ?: return@withLock true
      withTimeoutOrNull(longestRound) { send(plan, address) } ?: goOnLater(plan)
    }
  }

  private suspend fun send(plan: CameraPlan, address: String): Boolean {
    val seen = seenNow()
    val waiting = waitingFor(plan)
    if (waiting == null) {
      note(plan, Obstacle(Reason.NO_ACCESS))
      return true
    }
    val isDone = delivery.deliver(address, Order(plan), waiting)
    if (memory.obstacle == null) memory.rememberSeen(plan, seen)
    return isDone
  }

  private fun note(plan: CameraPlan, obstacle: Obstacle?) {
    if (memory.obstacle == obstacle) return
    memory.note(plan, obstacle)
    news.tryEmit(Unit)
  }

  private fun goOnLater(plan: CameraPlan): Boolean {
    watch.sendPhotos(plan.choice.onlyCharging)
    return true
  }

  private fun seenNow(): String? = phone.rollState()?.let { "$it ${phone.access().value}" }

  private fun waitingFor(plan: CameraPlan): List<Picture>? = try {
    if (phone.access() == PhotoAccess.NONE) {
      null
    } else {
      memory.unsent(plan.computer, roll.read(plan.since)).sortedByDescending { it.takenAt }
    }
  } catch (_: SecurityException) {
    null
  }

  private fun describe(plan: CameraPlan, access: PhotoAccess): Map<String, Any?> {
    val waiting = waitingFor(plan)?.size ?: 0
    val sent = memory.sentTo(plan.computer)
    val obstacle = obstacleOf(plan, access, waiting)
    if (waiting > 0 && obstacle == null) watch.sendPhotos(plan.choice.onlyCharging)
    return mapOf(
      "computer" to mapOf("id" to plan.computer.id, "name" to plan.computer.name),
      "folder" to plan.choice.folder,
      "everything" to plan.choice.everything,
      "onlyCharging" to plan.choice.onlyCharging,
      "sent" to sent.count,
      "lastSentAt" to sent.lastAt?.toDouble(),
      "waiting" to waiting,
      "obstacle" to obstacle?.copy(waiting = waiting)?.toMap(),
    )
  }

  private fun obstacleOf(plan: CameraPlan, access: PhotoAccess, waiting: Int): Obstacle? = when {
    access == PhotoAccess.NONE -> Obstacle(Reason.NO_ACCESS)
    waiting == 0 -> null
    phone.isMetered() -> Obstacle(Reason.WIFI)
    plan.choice.onlyCharging && !phone.isCharging() -> Obstacle(Reason.CHARGER)
    else -> memory.obstacle?.takeUnless { it.reason == Reason.NO_ACCESS }
  }

  private inner class Order(private val plan: CameraPlan) : ShelfOrder {
    override val computer = plan.computer
    override val isWanted get() = memory.plan == plan
    override val quietFor = UNTIL_A_FILE_IS_WRITTEN

    override fun shelfFor(picture: Picture) = Shelf(KIND, picture.takenAt, plan.choice.folder)

    override fun uriOf(picture: Picture) = roll.uriOf(picture)

    override fun hasSent(sha256: String) = memory.hasSent(computer, sha256)

    override fun arrived(picture: Picture, sha256: String) {
      memory.rememberSent(computer, picture, sha256)
      news.tryEmit(Unit)
    }

    override fun note(obstacle: Obstacle?) = note(plan, obstacle)
  }
}
