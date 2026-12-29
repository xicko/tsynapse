package expo.modules.tsynapsenative.mirror

import android.app.Notification
import android.content.pm.PackageManager
import android.content.res.Resources
import android.os.Bundle
import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat.MessagingStyle
import androidx.core.app.Person
import java.util.concurrent.TimeUnit

internal data class MirroredChatMessage(val content: MirroredNotification, val sender: String, val sentAt: Long)

internal sealed interface NotificationReading {
  data class Whole(val content: MirroredNotification, val isHidden: Boolean = false) : NotificationReading

  data class Chat(val messages: List<MirroredChatMessage>) : NotificationReading
}

internal data class Standing(val isSilent: Boolean = false, val channelName: String = "")

private val fastestClock = TimeUnit.MINUTES.toMillis(1)

private const val HIDDEN_TEXT = "Text hidden by Android"

internal class NotificationReader(
  private val packages: PackageManager,
  private val replacementText: String? = textInPlaceOfCodes(),
  private val offers: () -> Boolean = { false },
) {
  fun read(posted: StatusBarNotification, channelName: String = ""): NotificationReading? {
    val whole = readWhole(posted).copy(channelName = channelName)
    val messages = readMessages(posted, whole)
    return when {
      whole.body == replacementText -> NotificationReading.Whole(whole.copy(body = HIDDEN_TEXT), isHidden = true)
      messages.isNotEmpty() -> NotificationReading.Chat(messages)
      whole.title.isEmpty() && whole.body.isEmpty() -> null
      else -> NotificationReading.Whole(whole)
    }
  }

  private fun readWhole(posted: StatusBarNotification): MirroredNotification {
    val extras = posted.notification.extras
    return MirroredNotification(
      appId = posted.packageName,
      appName = packages.nameOf(posted.packageName),
      title = extras.text(Notification.EXTRA_TITLE, Notification.EXTRA_TITLE_BIG),
      body = extras.text(Notification.EXTRA_BIG_TEXT, Notification.EXTRA_TEXT).ifEmpty { extras.lines() },
      conversation = extras.text(Notification.EXTRA_CONVERSATION_TITLE),
      postedAt = posted.postTime,
      offer = if (offers()) readOffer(posted.notification) else OfferedActions.none,
      channelId = posted.notification.channelId.orEmpty(),
      category = posted.notification.category.orEmpty(),
    )
  }

  private fun readMessages(posted: StatusBarNotification, whole: MirroredNotification): List<MirroredChatMessage> {
    val style = MessagingStyle.extractMessagingStyleFromNotification(posted.notification) ?: return emptyList()
    return style.messages.filterNot { it.isFromOwner(style.user) }.mapNotNull { message ->
      val body = message.text?.toString()?.trim().orEmpty().ifEmpty { wordFor(message.dataMimeType) }
      val sender = message.person?.name?.toString()?.trim().orEmpty()
      if (body.isEmpty()) return@mapNotNull null
      val isBelievable = message.timestamp in 1..posted.postTime + fastestClock
      val content = whole.copy(
        title = titleOf(sender, style, whole),
        body = body,
        postedAt = if (isBelievable) message.timestamp else posted.postTime,
      )
      MirroredChatMessage(content, sender, message.timestamp)
    }
  }

  private fun titleOf(sender: String, style: MessagingStyle, whole: MirroredNotification): String = when {
    sender.isEmpty() -> whole.title
    style.isGroupConversation && whole.conversation.isNotEmpty() -> "${whole.conversation}: $sender"
    else -> sender
  }

  private fun MessagingStyle.Message.isFromOwner(owner: Person): Boolean {
    val sender = person ?: return true
    return if (sender.key != null || owner.key != null) {
      sender.key == owner.key
    } else {
      sender.name?.toString() == owner.name?.toString()
    }
  }

  private fun wordFor(mimeType: String?): String = when (mimeType?.substringBefore('/')) {
    null -> ""
    "image" -> "Picture"
    "video" -> "Video"
    "audio" -> "Audio"
    else -> "File"
  }

  private fun Bundle.text(vararg names: String): String =
    names.firstNotNullOfOrNull { name ->
      getCharSequence(name)?.toString()?.trim()?.takeIf { it.isNotEmpty() }
    }.orEmpty()

  private fun Bundle.lines(): String =
    getCharSequenceArray(Notification.EXTRA_TEXT_LINES)?.filterNotNull()?.joinToString("\n")?.trim().orEmpty()
}

private fun textInPlaceOfCodes(): String? {
  val texts = Resources.getSystem()
  val id = texts.getIdentifier("redacted_notification_message", "string", "android")
  return if (id == 0) null else texts.getString(id)
}
