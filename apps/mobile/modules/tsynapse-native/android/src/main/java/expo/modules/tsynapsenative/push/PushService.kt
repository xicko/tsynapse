package expo.modules.tsynapsenative.push

import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.schedule.WorkSchedule

internal class PushService : FirebaseMessagingService() {
  override fun onNewToken(token: String) = WorkSchedule(this).deliver()

  override fun onMessageReceived(message: RemoteMessage) {
    val shade = MessageShade(this)
    when (val withdrawal = readWithdrawal(message)) {
      null -> readPushed(message, System.currentTimeMillis())?.let(shade::show)
      else -> shade.takeBack(withdrawal)
    }
    Services.of(this).refreshWidgets()
  }

  override fun onDeletedMessages() = MessageShade(this).tellAboutLostMessages()
}
