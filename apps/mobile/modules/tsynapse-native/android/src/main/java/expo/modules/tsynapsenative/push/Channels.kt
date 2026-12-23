package expo.modules.tsynapsenative.push

import android.content.Context
import androidx.core.app.NotificationChannelCompat
import androidx.core.app.NotificationManagerCompat
import expo.modules.tsynapsenative.R

internal object Channels {
  const val URGENT = "urgent"
  const val DEFAULT = "default"
  const val QUIET = "quiet"
  const val CONNECTION = "connection"
  const val TRANSFERS = "transfers"

  private val pushChannels = setOf(URGENT, DEFAULT, QUIET)

  fun forMessage(requested: String?): String = requested?.takeIf { it in pushChannels } ?: DEFAULT

  fun create(context: Context) {
    val channels = listOf(
      channel(context, URGENT, NotificationManagerCompat.IMPORTANCE_HIGH, R.string.tsynapse_channel_urgent),
      channel(context, DEFAULT, NotificationManagerCompat.IMPORTANCE_DEFAULT, R.string.tsynapse_channel_default),
      channel(context, QUIET, NotificationManagerCompat.IMPORTANCE_LOW, R.string.tsynapse_channel_quiet),
      channel(context, CONNECTION, NotificationManagerCompat.IMPORTANCE_LOW, R.string.tsynapse_channel_connection),
      channel(context, TRANSFERS, NotificationManagerCompat.IMPORTANCE_LOW, R.string.tsynapse_channel_transfers),
    )
    NotificationManagerCompat.from(context).createNotificationChannelsCompat(channels)
  }

  private fun channel(context: Context, id: String, importance: Int, name: Int) =
    NotificationChannelCompat.Builder(id, importance).setName(context.getString(name)).build()
}
