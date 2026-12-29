package expo.modules.tsynapsenative.bubble

import android.app.Activity
import android.app.KeyguardManager
import android.content.Intent
import android.hardware.biometrics.BiometricManager.Authenticators.BIOMETRIC_WEAK
import android.hardware.biometrics.BiometricManager.Authenticators.DEVICE_CREDENTIAL
import android.hardware.biometrics.BiometricPrompt
import android.os.Bundle
import android.os.CancellationSignal
import android.os.SystemClock
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.logInfo
import expo.modules.tsynapsenative.look.AppColor
import expo.modules.tsynapsenative.push.openedAt
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull

private const val WHILE_BUSY = 3_000L
private const val WHILE_IDLE = 15_000L
private const val TYPING_PAUSE = 500L
private const val READING_TIME = 4_000L

@RequiresApi(30)
internal class BubbleActivity : Activity(), PageActions {
  private lateinit var page: BubblePage
  private lateinit var place: AnswerPlace
  private lateinit var reader: SessionReader
  private val services by lazy { Services.of(this) }
  private val somethingIsNew = Channel<Unit>(Channel.CONFLATED)
  private var color = AppColor.INDIGO
  private var visible: CoroutineScope? = null
  private var saving: Job? = null
  private var asking: CancellationSignal? = null
  private var isEntered = false
  private var hasNewText = false
  private var knownTitle: String? = null
  private var startedAt = 0L
  private val lockAgain: () -> Unit = { runOnUiThread { if (isEntered) recreate() } }

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    startedAt = SystemClock.elapsedRealtime()
    val sessionId = sessionIdOf(intent) ?: return finish()
    place = AnswerPlace(sessionId)
    reader = SessionReader(services.sessions, sessionId)
    showPage()
    services.appLock.listeners += lockAgain
  }

  override fun onDestroy() {
    super.onDestroy()
    services.appLock.listeners -= lockAgain
  }

  override fun onRestart() {
    super.onRestart()
    if (color != AppColor.of(this)) showPage()
  }

  private fun showPage() {
    color = AppColor.of(this)
    theme.applyStyle(color.style, true)
    setContentView(R.layout.tsynapse_bubble)
    page = BubblePage(this, this)
  }

  override fun onStart() {
    super.onStart()
    if (isFinishing) return
    visible = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    if (services.appLock.isOpen) enter() else page.showLocked()
  }

  override fun onResume() {
    super.onResume()
    if (!isFinishing && !isEntered && asking == null) unlock()
  }

  override fun onPause() {
    super.onPause()
    keepText()
  }

  override fun onStop() {
    super.onStop()
    visible?.cancel()
    visible = null
    asking?.cancel()
    asking = null
    if (!isEntered) return
    isEntered = false
    services.bubbles.left(place.sessionId)
    services.appLock.left()
  }

  override fun unlock() {
    if (isEntered) return
    if (!getSystemService(KeyguardManager::class.java).isDeviceSecure) return enter()
    val signal = CancellationSignal()
    asking?.cancel()
    asking = signal
    BiometricPrompt.Builder(this)
      .setTitle(getString(R.string.tsynapse_bubble_locked))
      .setAllowedAuthenticators(BIOMETRIC_WEAK or DEVICE_CREDENTIAL)
      .build()
      .authenticate(signal, mainExecutor, Recognition(signal))
  }

  override fun openApp(requestId: String?) {
    val app = openedAt(this, dataOf(place.sessionId, requestId)) ?: return
    startActivity(app.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
  }

  override fun typed(text: String) {
    if (!isEntered) return
    hasNewText = true
    saving?.cancel()
    saving = visible?.launch {
      delay(TYPING_PAUSE)
      keepText()
    }
  }

  override fun send() {
    keepText()
    services.answers.send(place)
  }

  private fun keepText() {
    saving?.cancel()
    if (!isEntered || !hasNewText) return
    hasNewText = false
    services.answers.write(place, page.text)
  }

  private fun dropText() {
    saving?.cancel()
    hasNewText = false
  }

  override fun deny(requestId: String) {
    page.allowAnswers(false)
    val answer = services.bubbles.deny(requestId)
    visible?.launch {
      val reply = answer.await()
      page.tell(
        when {
          reply is HubReply.Given -> getString(R.string.tsynapse_bubble_denied)
          reply is HubReply.Refused && reply.cameTooLate -> getString(R.string.tsynapse_bubble_too_late)
          reply is HubReply.Refused && reply.detail != null -> revealHidden(reply.detail)
          else -> getString(R.string.tsynapse_bubble_deny_failed)
        },
      )
      page.allowAnswers(true)
      somethingIsNew.trySend(Unit)
    }
  }

  private fun enter() {
    isEntered = true
    services.appLock.recognised()
    page.showLoading(services.bubbles.titleOf(place.sessionId) ?: getString(R.string.tsynapse_bubble_session))
    services.answers.forgetOutcome(place)
    page.putText(services.answers.draft(place))
    services.bubbles.opened(place.sessionId) { somethingIsNew.trySend(Unit) }
    visible?.launch { follow() }
    visible?.launch { services.answers.states.collect { showAnswer(it[place]) } }
  }

  private suspend fun follow() {
    while (true) {
      val reading = reader.read()
      show(reading)
      if (reading is SessionReading.Gone) return
      if (reading is SessionReading.Found) tellWhatIsShown(reading.session)
      val isBusy = reading !is SessionReading.Found || SessionReader.isBusy(reading.session)
      withTimeoutOrNull(if (isBusy) WHILE_BUSY else WHILE_IDLE) { somethingIsNew.receive() }
    }
  }

  private fun show(reading: SessionReading) {
    when (reading) {
      is SessionReading.Found -> show(reading)
      is SessionReading.Gone -> leaveFor(reading.isArchived)
      is SessionReading.Refused -> page.showAway(reading.detail)
      SessionReading.Away -> page.showAway(null)
    }
  }

  private fun show(found: SessionReading.Found) {
    val isFirst = !page.hasLines && found.lines.isNotEmpty()
    page.show(found)
    if (isFirst) {
      logInfo("a bubble showed its first text after ${SystemClock.elapsedRealtime() - startedAt} ms")
      reportFullyDrawn()
    }
  }

  private suspend fun tellWhatIsShown(session: SessionNow) {
    if (session.title != knownTitle) {
      knownTitle = session.title
      withContext(Dispatchers.IO) { services.bubbles.hasTitle(place.sessionId, session.title) }
    }
    reader.tellSeen(session)
  }

  private fun leaveFor(archive: Boolean) {
    if (archive) keepText() else dropText()
    page.showGone(archive)
    services.bubbles.removeSoon(place.sessionId, withDraft = !archive)
  }

  private fun showAnswer(state: AnswerState?) {
    page.showSending(state?.step == AnswerStep.SENDING)
    page.tell(state?.let(::describe))
    if (state?.isTaken != true) return
    page.putText(services.answers.draft(place))
    somethingIsNew.trySend(Unit)
    if (state.step == AnswerStep.WAITS_FOR_COMPUTER) return
    visible?.launch {
      delay(READING_TIME)
      services.answers.forgetOutcome(place)
    }
  }

  private fun describe(state: AnswerState): String {
    val detail = state.detail ?: return getString(textOf(state))
    return getString(R.string.tsynapse_bubble_refused, revealHidden(detail))
  }

  private inner class Recognition(private val signal: CancellationSignal) : BiometricPrompt.AuthenticationCallback() {
    override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) {
      if (asking !== signal) return
      asking = null
      enter()
    }
  }
}

internal fun textOf(state: AnswerState): Int = when (state.step) {
  AnswerStep.SENDING -> R.string.tsynapse_bubble_sending
  AnswerStep.SENT -> R.string.tsynapse_bubble_sent
  AnswerStep.WAITS_FOR_COMPUTER -> R.string.tsynapse_bubble_waits
  AnswerStep.REFUSED, AnswerStep.UNKNOWN -> R.string.tsynapse_bubble_not_sent
}
