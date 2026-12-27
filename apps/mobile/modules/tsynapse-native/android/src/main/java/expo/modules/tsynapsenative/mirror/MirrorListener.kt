package expo.modules.tsynapsenative.mirror

import android.app.NotificationManager
import android.content.ComponentName
import android.content.Context
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure

internal class MirrorListener : NotificationListenerService() {
  override fun onListenerConnected() {
    connected = this
    val ranking = currentRanking
    Services.of(this).listenerConnected(shownNow()) { key -> isSilent(key, ranking) }
  }

  override fun onNotificationPosted(notification: StatusBarNotification?) = onNotificationPosted(notification, null)

  override fun onNotificationPosted(notification: StatusBarNotification?, ranking: RankingMap?) {
    if (notification != null) Services.of(this).mirror.posted(notification, isSilent(notification.key, ranking))
  }

  override fun onNotificationRemoved(notification: StatusBarNotification?) {
    if (notification != null) Services.of(this).mirror.removed(notification, byOwnerOrApp = false)
  }

  override fun onNotificationRemoved(notification: StatusBarNotification?, ranking: RankingMap?, reason: Int) {
    if (notification != null) Services.of(this).mirror.removed(notification, byOwnerOrApp = reason in dismissals)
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

  private fun isSilent(key: String, ranking: RankingMap?): Boolean {
    val rank = Ranking()
    return ranking != null && ranking.getRanking(key, rank) && rank.importance in silentImportances
  }

  private fun shownNow(): List<StatusBarNotification> = try {
    activeNotifications?.filterNotNull().orEmpty()
  } catch (failure: RuntimeException) {
    logFailure("reading what is shown", failure)
    emptyList()
  }

  companion object {
    private val silentImportances = NotificationManager.IMPORTANCE_MIN..NotificationManager.IMPORTANCE_LOW

    private val dismissals = setOf(
      REASON_CLICK,
      REASON_CANCEL,
      REASON_CANCEL_ALL,
      REASON_APP_CANCEL,
      REASON_APP_CANCEL_ALL,
      REASON_GROUP_SUMMARY_CANCELED,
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
