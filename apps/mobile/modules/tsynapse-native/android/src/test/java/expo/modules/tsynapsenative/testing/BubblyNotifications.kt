package expo.modules.tsynapsenative.testing

import android.app.Notification
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Implementation
import org.robolectric.annotation.Implements
import org.robolectric.shadows.ShadowNotificationManager

@Implements(NotificationManager::class)
class BubblyNotifications : ShadowNotificationManager() {
  @Implementation
  fun areBubblesEnabled(): Boolean = areOnForThePhone

  @Implementation
  fun getBubblePreference(): Int = preference

  @Implementation
  override fun notify(tag: String?, id: Int, notification: Notification) {
    val bubble = notification.bubbleMetadata
    if (bubble != null) {
      rings += notification.flags and Notification.FLAG_ONLY_ALERT_ONCE == 0
      val isAllowed = preference == NotificationManager.BUBBLE_PREFERENCE_ALL && showsThem
      if (isAllowed && notification.shortcutId != null) {
        notification.flags = notification.flags or Notification.FLAG_BUBBLE
      }
    }
    super.notify(tag, id, notification)
  }

  companion object {
    var areOnForThePhone = true
    var preference = NotificationManager.BUBBLE_PREFERENCE_ALL
    var showsThem = true
    val rings = mutableListOf<Boolean>()

    fun startOver() {
      areOnForThePhone = true
      preference = NotificationManager.BUBBLE_PREFERENCE_ALL
      showsThem = true
      rings.clear()
    }
  }
}

internal fun installAppScreen() {
  val packages = shadowOf(context.packageManager)
  val screen = ComponentName(context, "Screen")
  packages.addActivityIfNotPresent(screen)
  packages.addIntentFilterForActivity(
    screen,
    IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) },
  )
}
