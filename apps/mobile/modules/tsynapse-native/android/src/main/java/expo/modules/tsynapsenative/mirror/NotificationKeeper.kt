package expo.modules.tsynapsenative.mirror

import android.service.notification.StatusBarNotification
import expo.modules.tsynapsenative.storage.NewNotification
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.ShownNotifications
import expo.modules.tsynapsenative.storage.fingerprint
import java.util.concurrent.TimeUnit

private val recently = TimeUnit.MINUTES.toMillis(10)

internal class SeenNotification(posted: StatusBarNotification, val reading: Reading) {
  val key = fingerprint(posted.key)
  val postTime = posted.postTime
  val shownTime = posted.notification.`when`
}

internal class NotificationKeeper(
  private val shown: ShownNotifications,
  private val outbox: Outbox,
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

  fun removed(key: String, byOwnerOrApp: Boolean) {
    shown.forget(fingerprint(key))
    if (byOwnerOrApp) outbox.dismiss(fingerprint(key))
  }

  private fun mirrorsSince(): Long? {
    val since = shown.mirrorsSince ?: return null
    if (since <= now()) return since
    return (now() - recently).also { shown.mirrorsSince = it }
  }

  private fun newOnes(seen: SeenNotification, since: Long): List<NewNotification> = when (val reading = seen.reading) {
    is Reading.Whole -> {
      val isNew = shown.isNew(seen.key, reading.content.fingerprint(seen.shownTime))
      val news = NewNotification(reading.content.appId, reading.content.toJson(), seen.key, isMessage = reading.isHidden)
      if (isNew) listOf(news) else emptyList()
    }
    is Reading.Chat -> reading.messages
      .filter { shown.isNewMessage(it.fingerprint()) && it.content.postedAt >= since }
      .map { NewNotification(it.content.appId, it.content.toJson(), seen.key, isMessage = true) }
  }

  private fun MirroredNotification.fingerprint(shownTime: Long) =
    fingerprint(appId, appName, title, body, conversation, shownTime)

  private fun ChatMessage.fingerprint() = fingerprint(content.appId, sender, content.body, sentAt)
}
