package expo.modules.tsynapsenative.mirror

import android.app.Notification
import android.content.pm.PackageManager
import android.os.Bundle
import android.service.notification.StatusBarNotification

internal class NotificationReader(private val packages: PackageManager) {
  fun read(posted: StatusBarNotification): MirroredNotification? {
    val extras = posted.notification.extras
    val title = extras.text(Notification.EXTRA_TITLE, Notification.EXTRA_TITLE_BIG)
    val body = extras.text(Notification.EXTRA_BIG_TEXT, Notification.EXTRA_TEXT).ifEmpty { extras.lines() }
    if (title.isEmpty() && body.isEmpty()) return null
    return MirroredNotification(
      appId = posted.packageName,
      appName = appName(posted.packageName),
      title = title,
      body = body,
      conversation = extras.text(Notification.EXTRA_CONVERSATION_TITLE),
      postedAt = posted.postTime,
    )
  }

  private fun appName(packageName: String): String = try {
    packages.getApplicationLabel(packages.getApplicationInfo(packageName, 0)).toString()
  } catch (_: PackageManager.NameNotFoundException) {
    ""
  }

  private fun Bundle.text(vararg names: String): String =
    names.firstNotNullOfOrNull { name ->
      getCharSequence(name)?.toString()?.trim()?.takeIf { it.isNotEmpty() }
    }.orEmpty()

  private fun Bundle.lines(): String =
    getCharSequenceArray(Notification.EXTRA_TEXT_LINES)?.filterNotNull()?.joinToString("\n")?.trim().orEmpty()
}
