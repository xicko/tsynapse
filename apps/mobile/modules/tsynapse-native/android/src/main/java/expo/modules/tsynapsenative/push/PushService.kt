package expo.modules.tsynapsenative.push

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.atwork.readAgentsAtWork
import expo.modules.tsynapsenative.ring.Way
import expo.modules.tsynapsenative.ring.ringing
import expo.modules.tsynapsenative.schedule.WorkSchedule

private const val NUDGE = "nudge"
private const val FILES = "files"

internal class PushService : FirebaseMessagingService() {
  override fun onNewToken(token: String) = WorkSchedule(this).deliver()

  override fun onMessageReceived(message: RemoteMessage) {
    val services = Services.of(this)
    val now = System.currentTimeMillis()
    services.settings.lastMessageAt = now
    if (message.data[NUDGE] == FILES) return services.lookForFiles()
    readAgentsAtWork(message, now)?.let { return services.showAgentsAtWork(it) }
    when (val withdrawal = readWithdrawal(message)) {
      null -> readPushed(message, now)?.let { show(it, services) }
      else -> {
        MessageShade(this).takeBack(withdrawal)
        services.bubbles.takeBack(withdrawal)
      }
    }
    services.refreshWidgets()
  }

  private fun show(message: PushedMessage, services: Services) {
    val isOnScreen = services.bubbles.isOnPage(message) || OnScreen.shows(message)
    when {
      isOnScreen -> message.asRead()?.let(services::messageRead)
      !services.bubbles.show(message) -> MessageShade(this).show(message)
    }
    if (message.ringing == Way.LIGHT) WorkSchedule(this).blink(message.key)
  }

  override fun onDeletedMessages() = MessageShade(this).tellAboutLostMessages()
}
