package expo.modules.tsynapsenative.update

import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.os.Build
import android.os.SystemClock
import expo.modules.tsynapsenative.failures.AppFailures
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.transfers.DamagedFileException
import expo.modules.tsynapsenative.transfers.FullPhoneException
import expo.modules.tsynapsenative.transfers.TransferException
import expo.modules.tsynapsenative.transfers.WifiNeededException
import expo.modules.tsynapsenative.tryTo
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.util.concurrent.TimeUnit

private const val LONGEST_INSTALL = 120_000L
private const val TOO_MANY_ENDS = 2
private val lately = TimeUnit.MINUTES.toMillis(10)
private val timeToAnswer = TimeUnit.MINUTES.toMillis(LEFT_ALONE_MINUTES)

internal interface UpdatePlans {
  fun lookNow()

  fun lookWhenLeftAlone()
}

internal class Updates(
  private val context: Context,
  private val hubUrl: () -> String?,
  private val hub: HubLink,
  private val download: AppDownload,
  private val memory: UpdateMemory,
  private val trials: AppTrials,
  private val plans: UpdatePlans,
  private val rest: Rest,
  private val failures: AppFailures,
  private val mayMove: () -> Boolean,
  private val packages: Packages = PhonePackages(context),
  private val installer: Installer,
  private val openAgain: () -> Unit = {},
  private val phoneRuns: List<String> = Build.SUPPORTED_ABIS.toList(),
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  private val turn = Mutex()
  private val notice = UpdateNotice(context)
  private val shown = MutableStateFlow(UpdateView())

  @Volatile
  private var isPressed = false

  @Volatile
  private var noticeWaits = false

  @Volatile
  private var isBroken = false

  @Volatile
  private var handedOverAt = 0L

  val view: StateFlow<UpdateView> = shown.asStateFlow()

  val mayInstall: Boolean
    get() = installer.isAllowed

  val lastTook: Long?
    get() = memory.lastTook

  var isByItself: Boolean
    get() = memory.isByItself
    set(enabled) {
      memory.isByItself = enabled
      plans.lookNow()
    }

  fun installed(): AppIdentity = packages.installed()

  fun look() = plans.lookNow()

  fun processStarted() = tryTo("asking how often the app ended") {
    val ends = failures.lately(lately).filter { it.kind.endedTheApp }
    if (ends.size >= TOO_MANY_ENDS && memory.isNewEnd(ends.first().at)) offerRepair()
  }

  fun offerRepair() = tryTo("offering a version that may repair the app") {
    logInfo("the app does not work, a newer version may repair it")
    isBroken = true
    memory.forgetAnswers()
    notice.hide()
    plans.lookNow()
  }

  fun installNow() {
    isPressed = true
    memory.forgetPutOff()
    plans.lookNow()
  }

  fun installFromNotice(release: String) {
    val offer = shown.value.offer
    if (offer != null && rest.hasUnfinishedWork) notice.askAboutUnfinishedWork(offer) else installAnyway(release)
  }

  fun installAnyway(release: String) {
    noticeWaits = true
    notice.tellThatItRuns(release)
    installNow()
  }

  fun later() {
    shown.value.offer?.let { putOff(it.sha256) }
  }

  fun putOff(sha256: String) {
    memory.putOff(sha256)
    notice.hide()
    shown.update { if (it.step in asks && it.offer?.sha256 == sha256) it.copy(step = Step.PUT_OFF) else it }
  }

  fun appIsInFront(inFront: Boolean) {
    rest.appIsInFront(inFront)
    trials.appIsInFront(inFront)
    if (!inFront && trials.isOnTrial) plans.lookNow()
    if (inFront && !noticeWaits && !isBroken) notice.hide()
    if (isInstalling) memory.comesBack = inFront
    if (!inFront && shown.value.step == Step.WAITS_FOR_REST) plans.lookWhenLeftAlone()
  }

  suspend fun follow(): Boolean = turn.withLock {
    if (isInstalling) return true
    withContext(Dispatchers.IO) {
      val found = step()
      if (found != null) {
        show(found)
        isPressed = false
      }
      found?.step != Step.HUB_AWAY
    }
  }

  private val isInstalling: Boolean
    get() = shown.value.step == Step.INSTALLING && uptime() - handedOverAt < LONGEST_INSTALL

  private suspend fun step(): UpdateView? {
    val hubUrl = hubUrl() ?: return UpdateView()
    val list = hub.read(hubUrl, "programs", whenMissing = JSONObject()) ?: return shown.value.copy(step = Step.HUB_AWAY)
    val offer = offerIn(list, phoneRuns)
    val own = packages.installed()
    val obstacle = obstacleFor(offer, own)
    download.dropAllBut(offer.takeIf { obstacle == null })
    if (offer == null || obstacle != null) {
      trials.tell(hubUrl, own, follows = memory.isByItself && obstacle != Step.OTHER_KEY)
      return UpdateView(obstacle ?: Step.NOT_OFFERED, offer)
    }
    val halt = if (isPressed) null else haltFor(offer) ?: waitForTrial(hubUrl, offer, own, isReady = false)
    if (halt != null) {
      if (halt.step in doesNotFollow) trials.tell(hubUrl, own, follows = false)
      return halt
    }
    return try {
      val apk = download.fetch(hubUrl, offer, { isPressed || mayMove() }) { reached ->
        shown.value = UpdateView(Step.DOWNLOADING, offer, reached)
      }
      installWhenAtRest(hubUrl, apk, offer, own)
    } catch (failure: TransferException) {
      logFailure("downloading the new app", failure)
      viewOf(failure, offer)
    }
  }

  private fun obstacleFor(offer: OfferedApp?, own: AppIdentity): Step? = when {
    offer == null -> Step.NOT_OFFERED
    offer.versionCode <= own.versionCode -> Step.CURRENT
    own.isTestBuild -> Step.TEST_BUILD
    offer.certificate !in own.certificates -> Step.OTHER_KEY
    else -> null
  }

  private fun haltFor(offer: OfferedApp): UpdateView? {
    val failed = memory.recentFailure(offer.sha256)
    if (failed != null) return UpdateView(failed.step, offer, detail = failed.detail)
    if (memory.isPutOff(offer.sha256)) return UpdateView(Step.PUT_OFF, offer)
    if (isBroken) waitsForAnswer(offer)
    if (memory.isByItself) return null
    if (!rest.isInFront) waitsForAnswer(offer)
    return UpdateView(Step.SWITCHED_OFF, offer)
  }

  private suspend fun waitForTrial(hubUrl: String, offer: OfferedApp, own: AppIdentity, isReady: Boolean): UpdateView? {
    val asksOwner = memory.askedRecently(offer.sha256)
    if (isBroken || asksOwner) {
      trials.tell(hubUrl, own, follows = !asksOwner)
      return null
    }
    val turn = trials.ask(hubUrl, own, offer.versionCode, isReady) ?: return UpdateView(Step.HUB_AWAY, offer)
    if (turn.goes || isPressed) return null
    notice.hide()
    memory.forgetTold()
    return UpdateView(Step.WAITS_FOR_TRIAL, offer, trial = turn.trial)
  }

  private fun viewOf(failure: TransferException, offer: OfferedApp): UpdateView = when (failure) {
    is WifiNeededException -> UpdateView(Step.WAITS_FOR_WIFI, offer, shown.value.done)
    is FullPhoneException -> UpdateView(Step.PHONE_FULL, offer)
    is DamagedFileException -> failed(Step.DAMAGED, offer.sha256, offer)
    else -> UpdateView(Step.HUB_AWAY, offer, shown.value.done)
  }

  private suspend fun installWhenAtRest(hubUrl: String, apk: File, offer: OfferedApp, own: AppIdentity): UpdateView? {
    if (!isTheOffered(packages.read(apk), offer, own)) {
      download.dropAllBut(null)
      return failed(Step.UNTRUSTED, offer.sha256, offer)
    }
    if (!isPressed) {
      whyNotYet(offer)?.let { return UpdateView(it, offer, offer.size) }
      waitForTrial(hubUrl, offer, own, isReady = true)?.let { return it }
    }
    if (!isPressed) whyNotYet(offer)?.let { return UpdateView(it, offer, offer.size) }
    memory.wasPressed = isPressed
    memory.comesBack = rest.isInFront
    memory.installBegins()
    handedOverAt = uptime()
    shown.value = UpdateView(Step.INSTALLING, offer, offer.size)
    logInfo("Android gets version ${offer.release} of the app")
    return try {
      installer.install(apk, offer, isPressed)?.let(::androidAnswered)
      null
    } catch (failure: IOException) {
      logFailure("handing the new app to Android", failure)
      UpdateView(Step.PHONE_FULL, offer)
    } catch (failure: RuntimeException) {
      logFailure("handing the new app to Android", failure)
      failed(Step.REFUSED, offer.sha256, offer, failure.message)
    }
  }

  private fun whyNotYet(offer: OfferedApp): Step? = when {
    memory.isPutOff(offer.sha256) -> Step.PUT_OFF
    !memory.isByItself -> Step.SWITCHED_OFF
    memory.askedRecently(offer.sha256) -> Step.CONFIRM
    rest.isInFront || waitsForAnswer(offer) || !rest.isDeep -> Step.WAITS_FOR_REST
    else -> null
  }

  private fun waitsForAnswer(offer: OfferedApp): Boolean {
    memory.toldAgo(offer.sha256)?.let { return it < timeToAnswer }
    if (!notice.ask(offer, memory.isByItself, isRepair = isBroken)) return false
    memory.rememberTold(offer.sha256)
    if (memory.isByItself) plans.lookWhenLeftAlone()
    return true
  }

  private fun show(view: UpdateView) {
    shown.value = view
    if (noticeWaits && view.step in failedSteps) notice.tellThatItFailed()
    noticeWaits = false
  }

  private fun isTheOffered(found: AppIdentity?, offer: OfferedApp, own: AppIdentity): Boolean =
    found != null && found.packageName == own.packageName && found.versionCode == offer.versionCode &&
      found.versionCode > own.versionCode && found.certificates == own.certificates

  private fun failed(step: Step, sha256: String, offer: OfferedApp?, detail: String? = null): UpdateView {
    memory.rememberFailure(sha256, step, detail)
    return UpdateView(step, offer, detail = detail)
  }

  fun androidAnswered(answer: Answer) {
    val offer = shown.value.offer?.takeIf { it.sha256 == answer.sha256 }
    if (answer.status in waitsForOwner) {
      notice.hide()
      show(UpdateView(Step.CONFIRM, offer, offer?.size ?: 0))
    }
    when (answer.status) {
      PackageInstaller.STATUS_SUCCESS -> return
      PackageInstaller.STATUS_PENDING_USER_ACTION -> ask(answer)
      PackageInstaller.STATUS_FAILURE_ABORTED -> memory.rememberAsked(answer.sha256)
      PackageInstaller.STATUS_FAILURE_STORAGE -> show(UpdateView(Step.PHONE_FULL, offer))
      else -> show(failed(Step.REFUSED, answer.sha256, offer, answer.message))
    }
    isPressed = false
  }

  private fun ask(answer: Answer) {
    val confirmation = answer.confirmation ?: return
    memory.rememberAsked(answer.sha256)
    if (isPressed && rest.isInFront) {
      context.startActivity(confirmation.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    } else {
      notice.askToInstall(answer.release, confirmation)
    }
  }

  fun wasReplaced() {
    memory.installEnded()
    logInfo("the new app is in its place, after ${memory.lastTook} ms")
    if (memory.wasPressed || memory.wasTold) {
      notice.tellThatItIsDone(packages.installed().versionName)
    } else {
      notice.hide()
    }
    if (memory.comesBack) openAgain()
    memory.forgetAll()
    trials.beginAnew()
    plans.lookNow()
    download.dropAllBut(null)
  }

  fun phoneStarted() = memory.forgetAsked()

  private companion object {
    val waitsForOwner =
      setOf(PackageInstaller.STATUS_PENDING_USER_ACTION, PackageInstaller.STATUS_FAILURE_ABORTED)
    val asks = setOf(Step.SWITCHED_OFF, Step.WAITS_FOR_WIFI, Step.WAITS_FOR_REST, Step.CONFIRM)
    val doesNotFollow = setOf(Step.SWITCHED_OFF, Step.PUT_OFF, Step.DAMAGED, Step.UNTRUSTED, Step.REFUSED)
    val failedSteps = setOf(Step.HUB_AWAY, Step.PHONE_FULL, Step.DAMAGED, Step.UNTRUSTED, Step.REFUSED)
  }
}
