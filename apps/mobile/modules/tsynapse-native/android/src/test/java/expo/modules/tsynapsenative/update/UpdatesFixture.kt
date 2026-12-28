package expo.modules.tsynapsenative.update

import android.content.Intent
import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.failures.AppFailures
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.testing.FakeProgramHub
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.Alarm
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.transfers.ShortPatience
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.sha256
import kotlinx.coroutines.runBlocking
import org.json.JSONArray
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.util.concurrent.TimeUnit

internal val releaseKey = "c".repeat(64)

internal class FakeInstaller : Installer {
  override var isAllowed = true
  var problem: Exception? = null
  var answer: InstallResult? = null
  val installed = mutableListOf<String>()
  val awaited = mutableListOf<Boolean>()

  override suspend fun install(apk: File, offer: OfferedApp, isAwaited: Boolean): InstallResult? {
    awaited += isAwaited
    problem?.let { throw it }
    installed += apk.readText()
    return answer
  }
}

internal class FakePackages : Packages {
  var own = AppIdentity("com.xicko.tsynapse", 100, "2026-12-01-0123456789ab", setOf(releaseKey))
  var offered: AppIdentity? = own.copy(versionCode = 200)

  override fun installed() = own

  override fun read(apk: File) = offered
}

internal class FakePlans : UpdatePlans {
  var now = 0
  var later = 0

  override fun lookNow() {
    now += 1
  }

  override fun lookWhenLeftAlone() {
    later += 1
  }
}

internal class UpdatesFixture : AutoCloseable {
  val hub = FakeProgramHub("the next version of the app".toByteArray())
  val packages = FakePackages()
  val installer = FakeInstaller()
  val plans = FakePlans()
  var isMetered = false
  var transfersMove = false
  var freeSpace = Long.MAX_VALUE
  var now = 1_800_000_000_000
  var uptime = 5_000_000L
  var openedAgain = 0

  val digest: String
    get() = sha256().apply { update(hub.app) }.hex()

  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val guard = TailnetGuard({ false }, { false })
  val memory = UpdateMemory(database) { now }
  val rest = Rest({ transfersMove }) { uptime }
  val failures = AppFailures(context, database) { now }
  var updates = startProcess()

  init {
    Channels.create(context)
    settings.useHub(hub.url)
    offers()
  }

  fun startProcess() = Updates(
    context = context,
    hubUrl = settings::hubUrl,
    hub = HubLink(HubApi(guard, 2_000), settings),
    download = AppDownload(context.cacheDir, FileApi(guard), { freeSpace }) { ShortPatience(Alarm(), 1) },
    memory = memory,
    trials = AppTrials(HubLink(HubApi(guard, 2_000), settings), database, failures, { now }) { uptime },
    plans = plans,
    rest = rest,
    failures = failures,
    mayMove = { !isMetered },
    packages = packages,
    installer = installer,
    openAgain = { openedAgain += 1 },
    phoneRuns = listOf("arm64-v8a"),
    uptime = { uptime },
  )

  fun offers(change: JSONObject.() -> Unit = {}) {
    val app = JSONObject()
      .put("name", "tsynapse-android-arm64.apk")
      .put("os", "android")
      .put("arch", "arm64")
      .put("bundle", "apk")
      .put("versionCode", 200)
      .put("certificate", releaseKey)
      .put("sizeBytes", hub.app.size)
      .put("sha256", digest)
      .apply(change)
    answers(JSONObject().put("version", "2026-12-24-ba9876543210").put("items", JSONArray()).put("apps", JSONArray().put(app)))
  }

  fun answers(list: JSONObject) {
    hub.list = { TestHub.json(list.toString()) }
  }

  fun hubSays(goes: Boolean, state: String = "trying", triedBy: String? = "Bench", onScreenSeconds: Int = 180) {
    val turn = JSONObject().put("goes", goes).put("state", state).putOpt("triedBy", triedBy)
    turn.put("onScreenSeconds", onScreenSeconds).put("neededSeconds", 300)
    hub.turn = { TestHub.json(turn.toString()) }
  }

  fun follow(): UpdateStep {
    runBlocking { updates.follow() }
    return updates.view.value.step
  }

  fun androidSays(status: Int, message: String? = null, confirmation: Intent? = null) {
    val offer = checkNotNull(updates.view.value.offer)
    updates.androidAnswered(InstallResult(status, offer.release, offer.sha256, message, confirmation))
  }

  fun asksToConfirm() =
    androidSays(PackageInstaller.STATUS_PENDING_USER_ACTION, confirmation = Intent("android.content.pm.action.CONFIRM"))

  fun aDayPasses() = pass(TimeUnit.DAYS.toMillis(1))

  fun minutesPass(minutes: Long) = pass(TimeUnit.MINUTES.toMillis(minutes))

  private fun pass(millis: Long) {
    now += millis
    uptime += millis
  }

  fun phoneIsFull() {
    installer.problem = IOException("no space left")
  }

  override fun close() {
    hub.close()
    database.close()
  }
}
