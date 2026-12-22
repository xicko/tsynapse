package expo.modules.tsynapsenative.mirror

import android.content.ComponentName
import android.content.Context
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.Services

internal class MirrorListener : NotificationListenerService() {
  override fun onNotificationPosted(notification: StatusBarNotification?) {
    if (notification != null) Services.of(this).mirror.posted(notification)
  }

  override fun onNotificationRemoved(notification: StatusBarNotification?) {
    if (notification != null) Services.of(this).mirror.removed(notification)
  }

  override fun onListenerDisconnected() = bindAgain(this)

  companion object {
    fun component(context: Context) = ComponentName(context, MirrorListener::class.java)

    fun isAllowed(context: Context): Boolean =
      context.packageName in NotificationManagerCompat.getEnabledListenerPackages(context)

    fun bindAgain(context: Context) {
      if (isAllowed(context)) requestRebind(component(context))
    }
  }
}
