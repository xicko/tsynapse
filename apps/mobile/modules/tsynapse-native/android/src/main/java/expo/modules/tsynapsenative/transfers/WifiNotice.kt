package expo.modules.tsynapsenative.transfers

import android.content.Context
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.connection.mayNotify
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.openAppIntent
import expo.modules.tsynapsenative.storage.ServiceSettings

private const val TAG = "tsynapse-transfer-wifi"
private const val ID = 1

internal class WifiNotice(private val context: Context, private val settings: ServiceSettings) {
  private val notifications = NotificationManagerCompat.from(context)

  @Synchronized
  fun show(waiting: List<Transfer>) {
    if (waiting.isEmpty()) return hide()
    val news = waiting.joinToString(" ") { "${it.id}:${it.done}" }
    if (news == settings.toldWaiting || !mayNotify(context)) return
    tell(waiting)
    settings.toldWaiting = news
  }

  @Synchronized
  fun tellAgain() {
    if (settings.toldWaiting.isNotEmpty()) settings.toldWaiting = ""
  }

  private fun hide() {
    notifications.cancel(TAG, ID)
    tellAgain()
  }

  private fun tell(waiting: List<Transfer>) {
    val entries = waiting.map { it.entryKey }.distinct()
    val only = waiting.first().takeIf { entries.size == 1 }
    val done = formatSize(waiting.sumOf { it.done })
    val size = formatSize(waiting.sumOf { it.size })
    val title = only?.let { it.group?.name ?: it.name }
      ?: context.resources.getQuantityString(R.plurals.tsynapse_transfers_wait_for_wifi, waiting.size, waiting.size)
    val goOn = TransferAction.USE_MOBILE_DATA.intent(context, entries)
    val notice = NotificationCompat.Builder(context, Channels.TRANSFERS)
      .setSmallIcon(R.drawable.tsynapse_notification)
      .setContentTitle(title)
      .setContentText(context.getString(R.string.tsynapse_transfer_waits_for_wifi, done, size))
      .setContentIntent(openAppIntent(context, TAG, storagePage))
      .setOnlyAlertOnce(true)
      .setLocalOnly(true)
      .addAction(0, context.getString(R.string.tsynapse_transfer_use_mobile_data), goOn)
    notifications.notify(TAG, ID, notice.build())
  }
}
