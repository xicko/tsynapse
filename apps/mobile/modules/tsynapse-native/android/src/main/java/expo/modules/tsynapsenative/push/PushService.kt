package expo.modules.tsynapsenative.push

import android.content.Intent
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.atwork.readAgentsAtWork
import expo.modules.tsynapsenative.locked.BEFORE_UNLOCK
import expo.modules.tsynapsenative.schedule.WorkSchedule

internal const val HUB_BACK = "hub-back"
private val hubIsAway = mapOf("hubAway" to "true")
private const val NUDGE = "nudge"
private const val FILES = "files"
private const val CLIPBOARD = "clipboard"
private const val ANSWERS = "answers"
private val drawnByFirebase = listOf("gcm.n.", "gcm.notification.")

private val Intent.wouldBeDrawnByFirebase: Boolean
  get() = extras?.keySet().orEmpty().any { name -> drawnByFirebase.any(name::startsWith) }

internal class PushService : FirebaseMessagingService() {
  override fun onNewToken(token: String) {
    Services.of(this).settings.forgetSentPushToken()
    WorkSchedule(this).deliver()
  }

  override fun handleIntent(intent: Intent) {
    val services = Services.of(this)
    if (services.seal.isAgreed && intent.wouldBeDrawnByFirebase) services.messageWasRefused() else super.handleIntent(intent)
  }

  override fun onMessageReceived(message: RemoteMessage) {
    val services = Services.of(this)
    if (BEFORE_UNLOCK in message.data) return
    if (message.data == hubIsAway) return WorkSchedule(this).lookAtTheHub()
    if (!services.seal.fits(message.data)) return services.messageWasRefused()
    val now = System.currentTimeMillis()
    services.settings.lastMessageAt = now
    when (message.data[NUDGE]) {
      FILES -> return services.lookForFiles()
      CLIPBOARD -> return services.arrivals.lookSoon()
      ANSWERS -> return services.carryOutAnswers()
    }
    if (message.data["category"] == HUB_BACK) {
      services.watch.forget()
      if (!services.settings.connectionNoticesEnabled) return
    }
    readAgentsAtWork(message, now)?.let { return services.showAgentsAtWork(it) }
    when (val withdrawal = readWithdrawal(message)) {
      null -> readPushed(message, now)?.let(services::showMessage)
      else -> services.takeBack(withdrawal)
    }
    services.widgets.refreshSoon()
  }

  override fun onDeletedMessages() {
    Services.of(this).lostMessages.wereLost()
    WorkSchedule(this).bringBackMessages()
  }
}
