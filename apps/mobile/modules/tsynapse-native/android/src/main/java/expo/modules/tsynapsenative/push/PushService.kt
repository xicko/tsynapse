package expo.modules.tsynapsenative.push

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.atwork.readAgentsAtWork
import expo.modules.tsynapsenative.locked.BEFORE_UNLOCK
import expo.modules.tsynapsenative.schedule.WorkSchedule

private const val NUDGE = "nudge"
private const val FILES = "files"
private const val CLIPBOARD = "clipboard"
private const val ANSWERS = "answers"

internal class PushService : FirebaseMessagingService() {
  override fun onNewToken(token: String) {
    Services.of(this).settings.forgetSentPushToken()
    WorkSchedule(this).deliver()
  }

  override fun onMessageReceived(message: RemoteMessage) {
    val services = Services.of(this)
    val now = System.currentTimeMillis()
    services.settings.lastMessageAt = now
    when (message.data[NUDGE]) {
      FILES -> return services.lookForFiles()
      CLIPBOARD -> return services.takeCopy()
      ANSWERS -> return services.carryOutAnswers()
    }
    if (BEFORE_UNLOCK in message.data) return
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
