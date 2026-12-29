package expo.modules.tsynapsenative.mirror

import android.app.NotificationManager
import android.content.ComponentName
import android.content.Context
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.Ending

internal class MirrorListener : NotificationListenerService() {
  override fun onListenerConnected() {
    connected = this
    val ranking = currentRanking
    Services.of(this).listenerConnected(shownNow()) { standingOf(it, ranking) }
  }

  override fun onNotificationPosted(notification: StatusBarNotification?) = onNotificationPosted(notification, null)

  override fun onNotificationPosted(notification: StatusBarNotification?, ranking: RankingMap?) {
    if (notification != null) Services.of(this).mirror.posted(notification, standingOf(notification, ranking))
  }

  override fun onNotificationRemoved(notification: StatusBarNotification?) {
    if (notification != null) Services.of(this).mirror.removed(notification, ending = null)
  }

  override fun onNotificationRemoved(notification: StatusBarNotification?, ranking: RankingMap?, reason: Int) {
    if (notification != null) Services.of(this).mirror.removed(notification, ending = endings[reason])
  }

  override fun onListenerDisconnected() {
    connected = null
    bindAgain(this)
    Services.of(this).apply {
      mirror.listenerDisconnected()
      use.look()
    }
  }

  override fun onDestroy() {
    if (connected === this) connected = null
    super.onDestroy()
  }

  private fun standingOf(posted: StatusBarNotification, ranking: RankingMap?): Standing {
    val rank = Ranking()
    if (ranking == null || !ranking.getRanking(posted.key, rank)) return Standing()
    val channel = rank.channel?.takeIf { it.id == posted.notification.channelId }
    return Standing(rank.importance in silentImportances, channel?.name?.toString().orEmpty())
  }

  private fun shownNow(): List<StatusBarNotification> = try {
    activeNotifications?.filterNotNull().orEmpty()
  } catch (failure: RuntimeException) {
    logFailure("reading what is shown", failure)
    emptyList()
  }

  companion object {
    private val silentImportances = NotificationManager.IMPORTANCE_MIN..NotificationManager.IMPORTANCE_LOW

    private val endings = mapOf(
      REASON_CLICK to Ending.OPENED,
      REASON_CANCEL to Ending.SWIPED,
      REASON_CANCEL_ALL to Ending.SWIPED,
      REASON_APP_CANCEL to Ending.BY_APP,
      REASON_APP_CANCEL_ALL to Ending.BY_APP,
      REASON_GROUP_SUMMARY_CANCELED to Ending.UNCLEAR,
    )

    @Volatile
    private var connected: MirrorListener? = null

    val isConnected: Boolean
      get() = connected != null

    fun shownNow(): List<StatusBarNotification>? = connected?.shownNow()

    fun component(context: Context) = ComponentName(context, MirrorListener::class.java)

    fun isAllowed(context: Context): Boolean =
      context.packageName in NotificationManagerCompat.getEnabledListenerPackages(context)

    fun bindAgain(context: Context) {
      if (isAllowed(context)) requestRebind(component(context))
    }

    fun bindIfAway(context: Context) {
      if (!isConnected) bindAgain(context)
    }
  }
}
