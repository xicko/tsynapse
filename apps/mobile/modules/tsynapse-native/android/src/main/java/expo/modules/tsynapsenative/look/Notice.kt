package expo.modules.tsynapsenative.look

import android.content.Context
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.R

internal fun noticeOn(context: Context, channel: String): NotificationCompat.Builder =
  NotificationCompat.Builder(context, channel)
    .setSmallIcon(R.drawable.tsynapse_notification)
    .setColor(context.getColor(AppColor.of(context).accent))
