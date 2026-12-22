package expo.modules.tsynapsenative.mirror

import android.app.Notification
import android.service.notification.StatusBarNotification

private const val HIDDEN_FLAGS =
  Notification.FLAG_ONGOING_EVENT or Notification.FLAG_FOREGROUND_SERVICE or Notification.FLAG_GROUP_SUMMARY

internal class NotificationFilter(ownPackage: String) {
  private val skippedApps = setOf(ownPackage, "io.heckel.ntfy", "com.xicko.tsync", "com.android.systemui")
  private val ongoingKinds = setOf(Notification.CATEGORY_TRANSPORT, Notification.CATEGORY_PROGRESS)

  fun accepts(posted: StatusBarNotification): Boolean {
    val notification = posted.notification
    return posted.packageName !in skippedApps &&
      notification.flags and HIDDEN_FLAGS == 0 &&
      notification.category !in ongoingKinds
  }
}
