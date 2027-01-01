package expo.modules.tsynapsenative.mocklocation

import android.content.Context
import android.os.SystemClock
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.mirror.unknownRoute
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withTimeoutOrNull
import org.json.JSONObject

private const val TIME_FOR_ALL = 18_000L
private const val BETWEEN_TRIES = 3_000L
private const val TRIES = 3

internal class MockLocations(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val memory: MockMemory,
  private val providers: MockProviders,
  private val alarm: EndAlarm,
  private val notice: LeftBehindNotice,
  private val scope: CoroutineScope,
  private val allowWithRoot: suspend () -> Boolean,
  private val startService: suspend () -> Unit,
  private val wasEndedByHand: () -> Boolean,
  private val tellLater: () -> Unit,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  private val talking = Mutex()
  private val acting = Mutex()
  private val shown = MutableStateFlow<MockLocation?>(null)
  private var hasLookedBack = false

  @Volatile
  private var stops = 0
  private var askedBy: String? = null
  private var begun: MockLocation? = null

  val current: StateFlow<MockLocation?> = shown.asStateFlow()
  val isRunning: Boolean
    get() = shown.value != null
  val alarmEndsItOnTime: Boolean
    get() = alarm.isExact

  fun processStarted() = inBackground("looking back at the mock location") {
    goOn()
    if (isDue && !catchUp()) tellLater()
  }

  fun lookNow() {
    memory.owesALook = true
    val isDone = runBlocking { withTimeoutOrNull(TIME_FOR_ALL) { lookUntilTheHubAnswers() } }
    if (isDone != true) tellLater()
  }

  private suspend fun lookUntilTheHubAnswers(): Boolean {
    repeat(TRIES) { tried ->
      if (tried > 0) delay(BETWEEN_TRIES)
      if (look()) return true
    }
    return false
  }

  suspend fun look(): Boolean {
    goOn()
    return talking.withLock { stopIsTold() && ask() && tellWhatIsUntold() }
  }

  private suspend fun stopIsTold() = memory.untold?.state != MockState.STOPPED || tellWhatIsUntold()

  suspend fun catchUp(): Boolean = if (isRunning || memory.owesALook) look() else talking.withLock { tellWhatIsUntold() }

  val isDue: Boolean
    get() = isRunning || memory.owesALook || memory.untold != null

  suspend fun goOn() = acting.withLock {
    if (hasLookedBack) return@withLock
    hasLookedBack = true
    val before = memory.revision
    val mock = memory.ofThisStart()?.takeUnless { it.isOver }
    if (mock != null && !wasEndedByHand()) return@withLock begin(mock)
    if (before != null) end(MockReport(before, MockState.STOPPED)) else giveBack()
  }

  suspend fun stopHere() {
    stops++
    goOn()
    acting.withLock { shown.value?.let { end(reportOf(it, null)) } }
    tellSoon()
  }

  suspend fun endWhenOver() {
    goOn()
    acting.withLock { shown.value?.takeIf { it.isOver }?.let { end(reportOf(it, null)) } }
    tellSoon()
  }

  suspend fun serviceWasRefused() {
    goOn()
    acting.withLock { shown.value?.let { end(reportOf(it, MockProblem.OTHER)) } }
    tellSoon()
  }

  suspend fun giveBackWhatIsLeft() {
    if (memory.hasTakenProviders) acting.withLock { if (!isRunning) giveBack() }
  }

  suspend fun hubChanged() = acting.withLock {
    if (askedBy == settings.hubUrl) return@withLock
    stops++
    end(null)
    memory.untold = null
  }

  suspend fun place(mock: MockLocation): Position? {
    val problem = when {
      mock.isOver -> null
      !providers.areAllowed -> MockProblem.NOT_ALLOWED
      !providers.locationIsOn -> MockProblem.LOCATION_OFF
      else -> mock.position().let { position -> put(position) ?: return position.also { noteThatItBegan(mock) } }
    }
    acting.withLock { if (shown.value === mock) end(reportOf(mock, problem)) }
    tellSoon()
    return null
  }

  private fun noteThatItBegan(mock: MockLocation) {
    if (begun === mock) return
    begun = mock
    if (!hasBegun(mock)) memory.begunStart = mock.firstRevision
  }

  private fun hasBegun(mock: MockLocation) = mock.firstRevision != null && mock.firstRevision == memory.begunStart

  private fun reportOf(mock: MockLocation, problem: MockProblem?) =
    MockReport(mock.revision, if (problem == null) MockState.STOPPED else MockState.FAILED, problem, hasBegun(mock))

  private fun put(position: Position): MockProblem? = trying("setting the mock location") { providers.put(position) }

  private inline fun trying(action: String, work: () -> Unit): MockProblem? = try {
    work()
    null
  } catch (_: SecurityException) {
    MockProblem.NOT_ALLOWED
  } catch (failure: RuntimeException) {
    logFailure(action, failure)
    MockProblem.OTHER
  }

  private suspend fun ask(): Boolean {
    val hubUrl = settings.hubUrl ?: return true
    val stopsBefore = stops
    val document = hub.mockLocation(hubUrl) ?: return false
    val readAt = uptime()
    acting.withLock {
      if (stops != stopsBefore || settings.hubUrl != hubUrl) return false
      when (val told = readToldLocation(document, readAt)) {
        null -> if (isRunning) end(null)

        else -> {
          dropReportsBefore(told.revision)
          carryOut(told, document, readAt)
        }
      }
      memory.owesALook = false
    }
    return true
  }

  private fun dropReportsBefore(revision: Long) {
    if (memory.untold.let { it != null && it.revision < revision }) memory.untold = null
  }

  private suspend fun carryOut(told: ToldLocation, document: JSONObject, readAt: Long) {
    val mock = told.mock
    if (mock == null) {
      if (isRunning || !told.phoneKnows) end(if (told.isStopped) MockReport(told.revision, MockState.STOPPED) else null)
      return
    }
    if (shown.value?.revision == told.revision && told.phoneKnows) return
    memory.keep(document, readAt)
    begin(mock)
  }

  private suspend fun begin(mock: MockLocation) {
    val problem = if (isRunning) null else take(mock) ?: trying("starting the service for the mock location") { startService() }
    if (problem != null) return end(reportOf(mock, problem))
    shown.value = mock
    askedBy = settings.hubUrl
    alarm.set(mock.millisLeft)
    memory.untold = MockReport(mock.revision, MockState.RUNNING, hasBegun = hasBegun(mock))
  }

  private suspend fun take(mock: MockLocation): MockProblem? {
    if (!providers.areAllowed && !hasBegun(mock)) allowWithRoot()
    if (!providers.areAllowed) return MockProblem.NOT_ALLOWED
    if (!providers.locationIsOn) return MockProblem.LOCATION_OFF
    memory.hasTakenProviders = true
    return trying("taking the place of the location") { providers.take() }
  }

  private fun end(report: MockReport?) {
    alarm.cancel()
    giveBack()
    memory.forget()
    shown.value = null
    if (report != null && settings.hubUrl != null) memory.untold = report
  }

  private fun giveBack() {
    val isLeft = !providers.giveBack() && memory.hasTakenProviders
    if (!isLeft && memory.hasTakenProviders) memory.hasTakenProviders = false
    notice.show(isLeft)
  }

  private fun tellSoon() {
    if (memory.untold == null) return
    inBackground("telling the hub about the mock location") { if (!talking.withLock { tellWhatIsUntold() }) tellLater() }
  }

  private fun inBackground(action: String, work: suspend () -> Unit) {
    scope.launch {
      try {
        work()
      } catch (cancelled: CancellationException) {
        throw cancelled
      } catch (failure: RuntimeException) {
        logFailure(action, failure)
      }
    }
  }

  private suspend fun tellWhatIsUntold(): Boolean {
    while (true) {
      val hubUrl = settings.hubUrl ?: return true
      val report = memory.untold ?: return true
      val answer = hub.asDevice(hubUrl) { url, deviceId -> reportMockLocation(url, deviceId, report.write()) }
      if (answer is HubAnswer.Refused) logInfo("the hub refused what the phone said of its mock location: ${answer.status}")
      if (answer is HubAnswer.Refused && answer.isAboutThisDevice) {
        endWhatWasRefused(report)
        return true
      }
      val isSettled = answer is HubAnswer.Accepted ||
        (answer is HubAnswer.Refused && (answer.isFinal || answer.status in unknownRoute))
      if (!isSettled) return false
      acting.withLock {
        if (memory.untold == report) memory.untold = null
        val isOver = answer is HubAnswer.Refused || (answer is HubAnswer.Accepted && answer.state in overAtTheHub)
        if (isOver && shown.value?.revision == report.revision) end(null)
      }
    }
  }

  private suspend fun endWhatWasRefused(report: MockReport) = acting.withLock {
    if (shown.value?.revision == report.revision) end(null)
    if (memory.untold == report && report.state == MockState.RUNNING) memory.untold = null
  }

  private companion object {
    val overAtTheHub = setOf("stopped", "failed")
  }
}
