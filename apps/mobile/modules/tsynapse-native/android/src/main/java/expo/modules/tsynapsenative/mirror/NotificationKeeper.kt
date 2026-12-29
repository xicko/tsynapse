package expo.modules.tsynapsenative.mirror

import android.app.Notification
import android.service.notification.StatusBarNotification
import expo.modules.tsynapsenative.storage.Ending
import expo.modules.tsynapsenative.storage.NewNotification
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.RemovalKind
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ShownChange
import expo.modules.tsynapsenative.storage.ShownNotifications
import expo.modules.tsynapsenative.storage.fingerprint
import java.util.concurrent.TimeUnit

private val recently = TimeUnit.MINUTES.toMillis(10)

internal class SeenNotification(posted: StatusBarNotification, val reading: NotificationReading, val isSilent: Boolean = false) {
  val key = fingerprint(posted.key)
  val postTime = posted.postTime
  val shownTime = posted.notification.`when`
  val changesQuietly = posted.notification.changesQuietly
}

private val Notification.changesQuietly: Boolean
  get() = flags and Notification.FLAG_ONLY_ALERT_ONCE != 0 || extras.getInt(Notification.EXTRA_PROGRESS_MAX) > 0

internal class NotificationKeeper(
  private val shown: ShownNotifications,
  private val outbox: Outbox,
  private val removals: Removals,
  private val now: () -> Long = System::currentTimeMillis,
) {
  fun keep(seen: SeenNotification): Boolean = outbox.atOnce {
    val since = mirrorsSince() ?: (seen.postTime - recently)
    newOnes(seen, since).map { outbox.add(it) }.any { it }
  }

  fun catchUp(active: List<SeenNotification>): Boolean = outbox.atOnce {
    val since = mirrorsSince()
    if (since == null) {
      active.forEach { newOnes(it, since = 0) }
      shown.mirrorsSince = now()
      false
    } else {
      active.filter { it.postTime >= since }.map { keep(it) }.any { it }
    }
  }

  fun removed(key: String, ending: Ending?): Boolean = outbox.atOnce {
    val shownAs = fingerprint(key)
    shown.forget(shownAs)
    if (ending != null) outbox.dismiss(shownAs)
    ending != null && removals.add(RemovalKind.SHOWN, shownAs, ending = ending)
  }

  private fun mirrorsSince(): Long? {
    val since = shown.mirrorsSince ?: return null
    if (since <= now()) return since
    return (now() - recently).also { shown.mirrorsSince = it }
  }

  private fun newOnes(seen: SeenNotification, since: Long): List<NewNotification> = when (val reading = seen.reading) {
    is NotificationReading.Whole -> {
      val change = shown.change(seen.key, reading.content.fingerprint(seen.shownTime))
      val news = NewNotification(
        appId = reading.content.appId,
        body = reading.content.toJson(),
        key = seen.key,
        isMessage = reading.isHidden,
        isSilent = seen.isSilent,
        isUpdate = change == ShownChange.UPDATED && seen.changesQuietly && !reading.isHidden,
      )
      if (change == ShownChange.NONE) emptyList() else listOf(news)
    }

    is NotificationReading.Chat ->
      reading.messages
        .filter { shown.isNewMessage(it.fingerprint()) && it.content.postedAt >= since }
        .map { NewNotification(it.content.appId, it.content.toJson(), seen.key, isMessage = true, isSilent = seen.isSilent) }
  }

  private fun MirroredNotification.fingerprint(shownTime: Long) =
    fingerprint(appId, appName, title, body, conversation, shownTime)

  private fun MirroredChatMessage.fingerprint() = fingerprint(content.appId, sender, content.body, sentAt)
}
