package expo.modules.tsynapsenative.push

import android.app.Notification
import android.content.Context
import android.service.notification.StatusBarNotification
import android.text.format.DateUtils
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.animals.Animals
import expo.modules.tsynapsenative.animals.enlarged
import expo.modules.tsynapsenative.bubble.answerAction
import expo.modules.tsynapsenative.look.noticeOn
import expo.modules.tsynapsenative.ring.RingWay
import expo.modules.tsynapsenative.ring.ring
import expo.modules.tsynapsenative.ring.ringing
import expo.modules.tsynapsenative.ring.untilStopped

internal const val PUSHED = 0
internal const val MOST_SHOWN = 40
private const val GOODBYE = 4_000L
private const val ANIMAL_SCALE = 2
private const val ID = "tsynapse.id"
private const val GIVES_WAY = "tsynapse.gives-way"
private const val SENT_AT = "tsynapse.sent-at"
private const val SENDS_AGAIN = "tsynapse.sends-again"
private const val LOST_MESSAGES = "lost-messages"
private val turn = Any()

internal class MessageShade(
  private val context: Context,
  private val gaveWay: (Map<String, String>) -> Unit = {},
) {
  private val notifications = NotificationManagerCompat.from(context)
  private val bundles = Bundles(context)

  fun show(message: PushedMessage, again: Boolean = false): Boolean {
    if (!mayNotify(context)) return false
    Channels.create(context)
    return synchronized(turn) {
      val isWanted = !RecentWithdrawals.covers(message) && !(again && shows(message.key))
      if (isWanted) post(message, again)
      isWanted
    }
  }

  private fun post(message: PushedMessage, again: Boolean) {
    val (earlier, others) = notifications.activeNotifications.partition { it.tag == message.key }
    val repeated = message.id != null && earlier.any { it.notification.extras.getString(ID) == message.id }
    val left = makeRoom(others)
    postNotice(context, message.key, PUSHED) { draw(message, repeated, again) }
    bundles.settle(left, message)
  }

  fun takeBack(withdrawal: Withdrawal) {
    RecentWithdrawals.remember(withdrawal)
    takeAway { it.tag in withdrawal.keys && withdrawal.covers(it.notification.sentAt) }
  }

  fun follow(key: String, text: String, again: NotificationCompat.Action?) {
    val shown = shown(key) ?: return
    val builder = noticeOn(context, NotificationCompat.getChannelId(shown) ?: Channels.DEFAULT)
      .setContentTitle(shown.extras.getCharSequence(Notification.EXTRA_TITLE))
      .setContentText(text)
      .setStyle(NotificationCompat.BigTextStyle().bigText(text))
      .setContentIntent(shown.contentIntent)
      .setDeleteIntent(shown.deleteIntent)
      .setOnlyAlertOnce(true)
      .setAutoCancel(true)
    if (again == null) builder.setTimeoutAfter(GOODBYE) else builder.addAction(again)
    builder.extras.putBoolean(SENDS_AGAIN, again != null)
    builder.extras.putString(ID, shown.extras.getString(ID))
    builder.extras.putBoolean(GIVES_WAY, shown.givesWay)
    builder.extras.putLong(SENT_AT, shown.sentAt)
    postNotice(context, key, PUSHED, builder::build)
  }

  fun remove(key: String) {
    takeAway { it.tag == key }
  }

  fun takeBundle(name: String): List<ReadMessage> = takeAway { it.notification.group == name }
    .mapNotNull { taken -> taken.notification.extras.getString(ID)?.let { ReadMessage(taken.tag, it) } }

  fun settle() = synchronized(turn) { bundles.settle(notifications.activeNotifications) }

  private fun takeAway(isOver: (StatusBarNotification) -> Boolean): List<StatusBarNotification> = synchronized(turn) {
    val (over, left) = notifications.activeNotifications.partition { it.id == PUSHED && isOver(it) }
    over.forEach { notifications.cancel(it.tag, it.id) }
    bundles.settle(left)
    over
  }

  fun shows(key: String): Boolean = shown(key) != null

  fun sendsAgain(key: String): Boolean = shown(key)?.extras?.getBoolean(SENDS_AGAIN) == true

  fun shows(key: String, id: String?): Boolean = id != null && shown(key)?.extras?.getString(ID) == id

  private fun shown(key: String): Notification? =
    notifications.activeNotifications.find { it.tag == key && it.id == PUSHED }?.notification

  fun tellAboutLostMessages() {
    show(
      PushedMessage(
        key = LOST_MESSAGES,
        id = null,
        title = context.getString(R.string.tsynapse_lost_messages_title),
        body = context.getString(R.string.tsynapse_lost_messages_text),
        channel = Channels.DEFAULT,
      ),
    )
  }

  fun forgetLostMessages() = remove(LOST_MESSAGES)

  private fun makeRoom(shown: List<StatusBarNotification>): List<StatusBarNotification> {
    val messages = shown.filter { it.id == PUSHED }
    val tooMany = messages.size + shown.count { it.id == BUNDLE } - MOST_SHOWN + 1
    val giveWay = messages
      .sortedWith(compareByDescending<StatusBarNotification> { it.notification.givesWay }.thenBy { it.postTime })
      .take(maxOf(tooMany, 0))
    giveWay.forEach { notifications.cancel(it.tag, it.id) }
    if (giveWay.isNotEmpty()) gaveWay(giveWay.associate { it.tag to it.notification.extras.getString(ID).orEmpty() })
    return shown - giveWay.toSet()
  }

  private val Notification.givesWay: Boolean
    get() = extras.getBoolean(GIVES_WAY)

  private val Notification.sentAt: Long
    get() = extras.getLong(SENT_AT)

  private fun draw(message: PushedMessage, repeated: Boolean, silent: Boolean): Notification {
    val builder = noticeOn(context, message.channel)
      .setContentTitle(message.title)
      .setContentText(message.body)
      .setStyle(NotificationCompat.BigTextStyle().bigText(message.body))
      .setPriority(Channels.priorityOf(message.channel))
      .setContentIntent(openAppIntent(context, message.key, message.data, message.messageId) { whenRead(message) })
      .setDeleteIntent(swipedAwayIntent(context, message))
      .setOnlyAlertOnce(repeated)
      .setSilent(silent)
      .setAutoCancel(true)
      .setGroup(message.bundle)
    if (message.channel != Channels.QUIET) builder.setDefaults(NotificationCompat.DEFAULT_ALL)
    message.happenedAt?.let { builder.setWhen(it).setShowWhen(true) }
    message.period?.let { (since, until) -> builder.setSubText(periodText(since, until)) }
    message.endsIn?.let { builder.setTimeoutAfter(it) }
    animalOf(message)?.let(builder::setLargeIcon)
    answerAction(context, message)?.let(builder::addAction)
    copyAction(context, message)?.let(builder::addAction)
    builder.extras.putString(ID, message.id)
    builder.extras.putBoolean(GIVES_WAY, message.givesWay)
    builder.extras.putLong(SENT_AT, message.sentAt)
    val way = message.ringing ?: return builder.build()
    val ringing = builder.ring(context, message.key, way).build()
    return if (way == RingWay.SOUND) ringing.untilStopped() else ringing
  }

  private fun animalOf(message: PushedMessage) =
    Animals(context).of(message.data["character"], isAwake = message.data["online"] == "true")?.enlarged(ANIMAL_SCALE)

  private fun periodText(since: Long, until: Long): String {
    val days = if (DateUtils.isToday(since)) 0 else DateUtils.FORMAT_SHOW_DATE or DateUtils.FORMAT_ABBREV_ALL
    return DateUtils.formatDateRange(context, since, until, DateUtils.FORMAT_SHOW_TIME or days)
  }
}
