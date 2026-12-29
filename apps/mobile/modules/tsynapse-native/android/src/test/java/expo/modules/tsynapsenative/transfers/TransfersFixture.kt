package expo.modules.tsynapsenative.transfers

import android.net.Uri
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.TransferTable
import expo.modules.tsynapsenative.testing.FakeDocuments
import expo.modules.tsynapsenative.testing.FakeFileHub
import expo.modules.tsynapsenative.testing.FakeMediaStore
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.hashOf
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import java.io.File
import java.net.InetAddress
import java.net.ServerSocket
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.atomic.AtomicInteger

private val quick = Timing(
  limits = Limits(connect = 1_000, answer = 2_000, silence = 1_000, chunkAnswer = 2_000),
  firstDelay = 4,
  lookEvery = 20,
)

internal class FakeTransferJobs : TransferJobs {
  val requests = CopyOnWriteArrayList<Need>()
  val hurries = CopyOnWriteArrayList<Need>()

  override fun request(need: Need) {
    requests += need
  }

  override fun hurry(need: Need) {
    hurries += need
  }
}

internal class TransfersFixture(
  private val savesIntoFolders: Boolean = false,
  private val offers: OfferWaits = OfferWaits(),
  private val handsOutFiles: Boolean = HANDS_OUT_FILES,
  private val listen: (InetAddress) -> ServerSocket = ::listenAt,
) : AutoCloseable {
  val hub = FakeFileHub()
  val provider = FakeDocuments.install()
  val folders = FakeMediaStore.install()
  val database = ServiceDatabase(context)
  val settings = ServiceSettings(database)
  val table = TransferTable(database)
  val jobs = FakeTransferJobs()
  val endings = CopyOnWriteArrayList<Ending>()

  @Volatile
  var drawn: ByteArray? = null

  val lateNews = AtomicInteger()
  val timesAskedForAddress = AtomicInteger()

  @Volatile
  var tailnetAddress: InetAddress? = InetAddress.getLoopbackAddress()

  @Volatile
  var isMetered = false
    set(metered) {
      field = metered
      transfers.look()
    }

  lateinit var link: HubLink
    private set

  lateinit var guard: TailnetGuard
    private set

  lateinit var scope: CoroutineScope
    private set

  var transfers = startProcess()
    private set

  init {
    settings.useHub(hub.url)
  }

  private fun startProcess(): Transfers {
    scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    guard = TailnetGuard({ false }, settings::hubIsOnTailnet)
    link = HubLink(HubApi(guard, 2_000), settings)
    val wifi = WifiRule({ isMetered }, settings::largeFilesOverMobileData, most = 2_000)
    val folders = PhoneFolders(context, savesIntoFolders)
    return Transfers(
      context = context,
      database = database,
      tailnetGuard = guard,
      settings = settings,
      hub = link,
      scope = scope,
      wifi = wifi,
      jobs = jobs,
      timing = quick.copy(offers = offers),
      folders = folders,
      artist = { _, _ -> drawn },
      tailnetAddress = {
        timesAskedForAddress.incrementAndGet()
        tailnetAddress
      },
      listen = listen,
      handsOutFiles = handsOutFiles,
      tellLater = { lateNews.incrementAndGet() },
    ).also { started ->
      scope.launch { started.endings.collect(endings::add) }
    }
  }

  fun killProcess() {
    scope.cancel()
    Thread.sleep(50)
    transfers = startProcess()
  }

  fun store(name: String, content: ByteArray): Chosen {
    val uri = provider.store(name, content)
    check(transfers.held.take(uri))
    return Chosen(uri, name, content.size.toLong(), "video/mp4", modifiedAt = 1_000)
  }

  fun upload(
    name: String,
    content: ByteArray,
    recipient: Recipient? = null,
    group: SentGroup? = null,
    folder: String? = null,
  ): String = runBlocking {
    transfers.upload(name, store(name, content), Delivery(recipient = recipient, group = group, folder = folder))
    name
  }

  fun download(fileId: String, content: ByteArray, sha256: String = hashOf(content)): String = runBlocking {
    hub.files[fileId] = content
    val file = Transfer(
      id = "download-$fileId",
      direction = Direction.DOWNLOAD,
      hubUrl = "",
      name = "$fileId.mp4",
      size = content.size.toLong(),
      startedAt = 0,
      mediaType = "video/mp4",
      sha256 = sha256,
      fileId = fileId,
      fileName = "$fileId.mp4",
    )
    transfers.download(listOf(file))
    "download-$fileId"
  }

  fun downloaded(id: String) = File(context.cacheDir, "downloads/$id/finished").listFiles().orEmpty().singleOrNull()

  fun part(id: String) = File(context.cacheDir, "downloads/$id/part")

  fun hold() = transfers.engine.hold(Holder.SCREEN)

  fun find(id: String): Transfer? = table.find(id)

  fun phaseOf(id: String): Phase? = transfers.now().find { it.transfer.id == id }?.shown?.phase

  fun waitForState(id: String, state: State) = waitUntil("$id is ${state.value}") { find(id)?.state == state }

  fun waitForEnd(id: String): Outcome {
    waitUntil("$id ended") { endings.any { it.transfer.id == id } }
    return endings.last { it.transfer.id == id }.outcome
  }

  fun accessible(): List<Uri> = context.contentResolver.persistedUriPermissions.map { it.uri }

  override fun close() {
    scope.cancel()
    hub.close()
    database.close()
  }
}

internal fun bytes(count: Int) = ByteArray(count) { (it * 31 + it / 251).toByte() }
