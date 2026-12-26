package expo.modules.tsynapsenative.bubble

import android.app.Notification
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.app.Person
import androidx.core.content.LocusIdCompat
import androidx.core.graphics.drawable.IconCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.push.swipedAwayIntent
import expo.modules.tsynapsenative.push.whenRead

private const val BUBBLE = 2
private const val HEIGHT_DP = 640
private const val UNREAD = "tsynapse.unread"
private const val CHANNEL = "tsynapse.bubble-channel"
private const val SCHEME = "session"

internal data class ShownBubble(
  val sessionId: String,
  val unread: List<Unread>,
  val channel: String,
  val isBubble: Boolean,
)

internal enum class Entrance { OPEN, RING, QUIET, SILENT }

internal fun sessionIdOf(intent: Intent?): String? =
  intent?.data?.takeIf { it.scheme == SCHEME }?.schemeSpecificPart?.takeIf(sessionShape::matches)

private val sessionShape = Regex("^[0-9a-fA-F-]{36}$")

internal class BubbleNotice(private val context: Context) {
  private val notifications = NotificationManagerCompat.from(context)

  val shown: List<ShownBubble>
    get() = notifications.activeNotifications
      .filter { it.id == BUBBLE && it.tag?.startsWith(shortcutIdOf("")) == true }
      .map { posted ->
        val extras = posted.notification.extras
        ShownBubble(
          sessionId = posted.tag.removePrefix(shortcutIdOf("")),
          unread = readUnread(extras.getString(UNREAD)),
          channel = extras.getString(CHANNEL) ?: Channels.AGENTS,
          isBubble = posted.notification.flags and Notification.FLAG_BUBBLE != 0,
        )
      }

  fun find(sessionId: String): ShownBubble? = shown.find { it.sessionId == sessionId }

  fun show(session: BubbledSession, unread: List<Unread>, channel: String, entrance: Entrance) {
    if (!mayNotify(context) || Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return
    Channels.create(context)
    notifications.notify(shortcutIdOf(session.id), BUBBLE, draw(session, unread, channel, entrance))
  }

  fun hide(sessionId: String) = notifications.cancel(shortcutIdOf(sessionId), BUBBLE)

  private fun draw(
    session: BubbledSession,
    unread: List<Unread>,
    channel: String,
    entrance: Entrance,
  ): Notification {
    val icon = iconOf(context, session)
    val newest = unread.lastOrNull()
    val message = newest?.asMessage(session, channel)
    val data = dataOf(session.id, newest?.approvalId)
    val builder = NotificationCompat.Builder(context, channel)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(session.title)
      .setContentText(newest?.text ?: context.getString(R.string.tsynapse_bubble_is_open))
      .setStyle(conversation(session, icon, unread))
      .setCategory(NotificationCompat.CATEGORY_MESSAGE)
      .setPriority(Channels.priorityOf(channel))
      .setShortcutId(shortcutIdOf(session.id))
      .setLocusId(LocusIdCompat(shortcutIdOf(session.id)))
      .setBubbleMetadata(bubble(session, icon, isRead = unread.isEmpty(), opens = entrance == Entrance.OPEN))
      .setContentIntent(
        openAppIntent(context, shortcutIdOf(session.id), data, newest?.messageId) { message?.let { whenRead(it, session.id) } }
      )
      .setOnlyAlertOnce(entrance != Entrance.RING)
      .setAutoCancel(true)
    message?.let { builder.setDeleteIntent(swipedAwayIntent(context, it, session.id)) }
    val isSilent = unread.isEmpty() || entrance == Entrance.SILENT
    if (isSilent && channel != Channels.QUIET) builder.setSilent(true)
    if (entrance == Entrance.RING && channel != Channels.QUIET) builder.setDefaults(NotificationCompat.DEFAULT_ALL)
    builder.extras.putString(UNREAD, writeUnread(unread))
    builder.extras.putString(CHANNEL, channel)
    return builder.build()
  }

  private fun conversation(
    session: BubbledSession,
    icon: IconCompat,
    unread: List<Unread>,
  ): NotificationCompat.MessagingStyle {
    val agent = personOf(session, icon)
    val owner = Person.Builder().setName(context.getString(R.string.tsynapse_bubble_you)).build()
    val conversation = NotificationCompat.MessagingStyle(owner)
    unread.forEach { conversation.addMessage(it.text, it.at, agent) }
    if (unread.isEmpty()) {
      conversation.addMessage(context.getString(R.string.tsynapse_bubble_is_open), session.usedAt, agent)
    }
    return conversation
  }

  private fun bubble(
    session: BubbledSession,
    icon: IconCompat,
    isRead: Boolean,
    opens: Boolean,
  ): NotificationCompat.BubbleMetadata {
    val about = Uri.fromParts(SCHEME, session.id, null)
    val page = Intent(context, BubbleActivity::class.java).setAction(Intent.ACTION_VIEW).setData(about)
    val closed = Intent(context, BubbleClosed::class.java).setData(about)
    return NotificationCompat.BubbleMetadata.Builder(PendingIntent.getActivity(context, 0, page, changeable), icon)
      .setDesiredHeight(HEIGHT_DP)
      .setAutoExpandBubble(opens)
      .setSuppressNotification(isRead)
      .setDeleteIntent(PendingIntent.getBroadcast(context, 0, closed, fixed))
      .build()
  }

  private companion object {
    const val fixed = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    val changeable = PendingIntent.FLAG_UPDATE_CURRENT or
      if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) PendingIntent.FLAG_MUTABLE else 0
  }
}
