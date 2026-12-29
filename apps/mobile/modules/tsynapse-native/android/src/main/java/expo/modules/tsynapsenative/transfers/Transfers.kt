package expo.modules.tsynapsenative.transfers

import android.content.Context
import android.net.Uri
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.documents.HeldDocuments
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.TransferTable
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File
import java.net.InetAddress
import java.net.ServerSocket

private const val MOST_ENDINGS = 1_024
private const val COPYING = 3_600_000L

internal data class ShownTransfer(val transfer: Transfer, val shown: Shown)

internal data class Ending(val transfer: Transfer, val outcome: Outcome)

internal data class Chosen(
  val uri: Uri,
  val name: String,
  val size: Long,
  val mediaType: String? = null,
  val modifiedAt: Long? = null,
  val lasts: Boolean = true,
)

internal data class Delivery(
  val keepSeconds: Long? = null,
  val recipient: Recipient? = null,
  val group: SentGroup? = null,
  val folder: String? = null,
  val key: String? = null,
)

internal data class Timing(
  val limits: Limits = Limits(),
  val firstDelay: Long = 1_000,
  val lookEvery: Long = 5_000,
  val offers: OfferWaits = OfferWaits(),
)

internal class Transfers(
  context: Context,
  database: ServiceDatabase,
  tailnetGuard: TailnetGuard,
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val scope: CoroutineScope,
  wifi: WifiRule,
  jobs: TransferJobs = TransferSchedule(context),
  timing: Timing = Timing(),
  private val folders: PhoneFolders = PhoneFolders(context),
  artist: Artist = PhoneArtist(context.contentResolver),
  tailnetAddress: () -> InetAddress? = { null },
  listen: (InetAddress) -> ServerSocket = ::listenAt,
  tellLater: () -> Unit = {},
  isReadElsewhere: (String) -> Boolean = { false },
  val handsOutFiles: Boolean = HANDS_OUT_FILES,
) {
  private val table = TransferTable(database)
  private val board = TransferBoard()
  private val alarm = Alarm()
  private val documents = Documents(context)
  private val files = DownloadFiles(context.cacheDir)
  private val copies = File(context.cacheDir, "uploads")
  private val leftByOldPicker = File(context.cacheDir, "DocumentPicker")
  private val ends =
    MutableSharedFlow<Ending>(extraBufferCapacity = MOST_ENDINGS, onBufferOverflow = BufferOverflow.DROP_OLDEST)

  val held = HeldDocuments(documents) { table.reads(it) || isReadElsewhere(it) }
  val endings: SharedFlow<Ending> = ends.asSharedFlow()
  val changes: SharedFlow<Unit> = board.changes

  private val sources = SourceFiles(documents, held)
  private val work = TransferWork(
    table = table,
    board = board,
    sources = sources,
    files = files,
    folders = folders,
    api = FileApi(tailnetGuard, timing.limits),
    artist = artist,
    alarm = alarm,
    wifi = wifi,
    ready = ReadyFiles(listen) { if (handsOutFiles) tailnetAddress() else null },
    meetHub = ::meetHub,
    firstDelay = timing.firstDelay,
    offerWaits = timing.offers,
    ended = { transfer, outcome -> ends.tryEmit(Ending(transfer, outcome)) },
  )

  val engine = TransferEngine(
    table = table,
    board = board,
    work = work,
    alarm = alarm,
    wifi = wifi,
    lastStop = LastStop(context, settings),
    hubUrl = settings::hubUrl,
    scope = scope,
    jobs = jobs,
    lookEvery = timing.lookEvery,
  )

  val notice = TransferNotice(context, ::now)
  private val outcomes = OutcomeNotice(context)
  private val news = TransferNews(table, settings, outcomes, tellLater)
  private val wifiNotice = WifiNotice(context, settings)
  private val isInFront = MutableStateFlow(false)
  val told: SharedFlow<Ending> = news.told

  init {
    scope.launch(Dispatchers.IO) { endings.collect(news::hear) }
    scope.launch(Dispatchers.IO) {
      board.heldBack.filterNotNull()
        .combine(isInFront) { waiting, inFront -> if (inFront) emptyList() else waiting }
        .collect(wifiNotice::show)
    }
  }

  private val hubUrl: String
    get() = settings.hubUrl.orEmpty()

  fun now(): List<ShownTransfer> =
    table.ofHub(hubUrl).filter { it.state != State.CANCELLED }.map { ShownTransfer(it, board.of(it)) }

  suspend fun upload(id: String, chosen: Chosen, delivery: Delivery = Delivery()) {
    val source = keep(chosen)
    val upload = Transfer(
      id = id,
      direction = Direction.UPLOAD,
      hubUrl = hubUrl,
      name = chosen.name,
      size = chosen.size,
      mediaType = chosen.mediaType,
      startedAt = System.currentTimeMillis(),
      source = source,
      keepSeconds = delivery.keepSeconds,
      recipient = delivery.recipient,
      group = delivery.group,
      folder = delivery.folder,
      directKey = delivery.key,
    )
    engine.add(listOf(upload))
    held.putDown(chosen.uri)
  }

  val savesIntoFolders: Boolean
    get() = folders.areThere

  fun find(id: String): Transfer? = table.find(id)

  suspend fun download(files: List<Transfer>) = withContext(Dispatchers.IO) {
    val address = hubUrl
    val owner = settings.deviceId
    val now = System.currentTimeMillis()
    val wanted = files.filterNot { isHere(it.id) }.map { file ->
      file.copy(hubUrl = address, startedAt = now, recipient = file.recipient?.takeIf { it.id == owner })
    }
    engine.add(wanted)
  }

  private fun isHere(id: String): Boolean {
    val known = find(id)?.takeIf { it.state == State.FINISHED } ?: return false
    val isGone = known.isGoneFromHere
    if (isGone) table.remove(id) else ends.tryEmit(Ending(known, Outcome.DOWNLOADED))
    return !isGone
  }

  suspend fun goOnAnew(id: String, way: Way?) = engine.change(listOf(id)) { known ->
    if (known.state != State.STOPPED) known else known.copy(state = State.RUNNABLE, problem = null, detail = null, way = way)
  }

  fun tryAgainNow() = alarm.ring()

  fun savedFile(id: String): SavedFile? = find(id)?.savedFile?.takeIf { folders.has(it.uri) }

  suspend fun choose(id: String, chosen: Chosen) {
    val source = keep(chosen)
    var unused: Source? = source
    engine.change(listOf(id)) { known ->
      when {
        !known.mayTakeAnotherFile -> known

        known.mayHaveArrived && known.size != chosen.size ->
          known.copy(state = State.NEEDS_FILE, problem = Problem.ANOTHER_FILE)

        else -> known.goingOnWith(chosen, source).also { unused = known.source }
      }
    }
    held.putDown(chosen.uri)
    unused?.let(sources::giveBack)
  }

  suspend fun takeTheHub(ids: List<String>) =
    engine.change(ids) { if (it.way == Way.DIRECT && it.isRunnable) it.copy(way = Way.HUB, done = 0) else it }

  suspend fun takeOver(earlier: List<Transfer>) = withContext(Dispatchers.IO) {
    earlier.forEach(table::add)
    tidy()
    engine.look()
  }

  suspend fun act(action: TransferAction, entryKeys: List<String>) {
    val ids = withContext(Dispatchers.IO) { idsOf(entryKeys.toSet()) }
    when (action) {
      TransferAction.PAUSE -> outcomes.tellPaused(if (entryKeys.isEmpty()) engine.pauseAll() else engine.pause(ids))

      TransferAction.CONTINUE -> {
        outcomes.forgetPaused()
        engine.goOn(ids)
      }

      TransferAction.USE_MOBILE_DATA -> engine.useMobileData(ids)
    }
  }

  private fun idsOf(entryKeys: Set<String>): List<String> =
    table.all().filter { it.entryKey in entryKeys || it.id in entryKeys }.map { it.id }

  suspend fun tellAboutIncompleteGroups() = withContext(Dispatchers.IO) { news.tellIncomplete(hubUrl) }

  fun appIsInFront(inFront: Boolean) {
    outcomes.appIsInFront(inFront)
    isInFront.value = inFront
    if (inFront) engine.hold(Holder.SCREEN) else engine.letGo(Holder.SCREEN)
  }

  fun look() {
    scope.launch(Dispatchers.IO) { engine.look() }
  }

  fun stopAsTheOwnerDid() {
    scope.launch(Dispatchers.IO) { engine.stopAsTheOwnerDid() }
  }

  fun tellAgain() = wifiNotice.tellAgain()

  private val Transfer.mayTakeAnotherFile: Boolean
    get() = isUpload && state != State.CANCELLED && state != State.FINISHED

  private fun Transfer.goingOnWith(chosen: Chosen, source: Source): Transfer {
    val again = copy(source = source, state = State.RUNNABLE, problem = null, detail = null)
    if (mayHaveArrived) return again.copy(isUnchecked = true)
    return again.copy(
      name = chosen.name,
      mediaType = chosen.mediaType,
      size = chosen.size,
      sha256 = null,
      isUnchecked = false,
      done = 0,
    )
  }

  private suspend fun keep(chosen: Chosen): Source = withContext(Dispatchers.IO) {
    if (chosen.lasts) return@withContext Source(chosen.uri.toString(), chosen.size, chosen.modifiedAt)
    val copy = File(copies, newKey())
    documents.copy(chosen.uri, copy)
    Source(Uri.fromFile(copy).toString(), copy.length())
  }

  private suspend fun meetHub() {
    if (settings.deviceId != null) return
    when (val answer = hub.identify(settings.hubUrl ?: throw UnreachableException("no hub is known"))) {
      is HubAnswer.Accepted -> Unit
      is HubAnswer.Refused -> throw RefusedException(answer.status, null)
      HubAnswer.Unreachable -> throw UnreachableException("the hub did not say who this is")
    }
  }

  private fun tidy() {
    val now = System.currentTimeMillis()
    val (forgotten, known) = table.all().partition { it.isForgotten(now, hubUrl) || it.isGoneFromHere }
    forgotten.forEach { table.remove(it.id) }
    files.dropAllBut(known.map { it.id }.toSet())
    leftByOldPicker.deleteRecursively()
    val copied = known.mapNotNull { it.source?.uri }.toSet()
    copies.listFiles()
      ?.filter { Uri.fromFile(it).toString() !in copied && now - it.lastModified() > COPYING }
      ?.forEach(File::delete)
    held.giveBackUnused()
  }

  private val Transfer.isGoneFromHere: Boolean
    get() = !isUpload && state == State.FINISHED && !files.hasFinished(this) &&
      savedFile?.let { folders.has(it.uri) } != true
}
