package expo.modules.tsynapsenative.bubble

import android.app.ActivityManager
import android.app.NotificationManager
import android.app.NotificationManager.BUBBLE_PREFERENCE_ALL
import android.app.NotificationManager.BUBBLE_PREFERENCE_SELECTED
import android.content.Context
import android.os.Build
import androidx.annotation.RequiresApi
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.mayNotify

internal enum class BubbleAccess {
  EVERYWHERE,
  THIS_SESSION,
  OTHER_SESSIONS,
  OFF,
  OFF_FOR_THE_PHONE,
  MESSAGES_OFF,
  UNSUPPORTED,
  ;

  val isAllowed: Boolean
    get() = this == EVERYWHERE || this == THIS_SESSION
}

internal class BubblePermission(private val context: Context) {
  private val notifications = context.getSystemService(NotificationManager::class.java)

  val isSupported: Boolean
    get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R &&
      !context.getSystemService(ActivityManager::class.java).isLowRamDevice

  fun of(sessionId: String): BubbleAccess = when {
    !isSupported || Build.VERSION.SDK_INT < Build.VERSION_CODES.R -> BubbleAccess.UNSUPPORTED

    !mayTell() -> BubbleAccess.MESSAGES_OFF

    Build.VERSION.SDK_INT < Build.VERSION_CODES.S ->
      if (notifications.areBubblesAllowed()) BubbleAccess.EVERYWHERE else BubbleAccess.OFF

    !notifications.areBubblesEnabled() -> BubbleAccess.OFF_FOR_THE_PHONE

    notifications.bubblePreference == BUBBLE_PREFERENCE_ALL -> BubbleAccess.EVERYWHERE

    notifications.bubblePreference != BUBBLE_PREFERENCE_SELECTED -> BubbleAccess.OFF

    isChosen(sessionId) -> BubbleAccess.THIS_SESSION

    else -> BubbleAccess.OTHER_SESSIONS
  }

  private fun mayTell(): Boolean {
    val compat = NotificationManagerCompat.from(context)
    val importance = compat.getNotificationChannelCompat(Channels.AGENTS)?.importance
    return mayNotify(context) && compat.areNotificationsEnabled() &&
      importance != NotificationManagerCompat.IMPORTANCE_NONE
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun isChosen(sessionId: String): Boolean {
    val channel = notifications.getNotificationChannel(Channels.AGENTS, shortcutIdOf(sessionId))
    return channel?.conversationId == shortcutIdOf(sessionId) && channel.canBubble()
  }
}
