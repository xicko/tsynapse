package expo.modules.tsynapsenative.push

import android.Manifest
import android.app.Notification
import android.content.Context
import android.content.pm.PackageManager
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat

internal fun mayNotify(context: Context): Boolean =
  ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

internal fun postNotice(context: Context, tag: String?, id: Int, draw: () -> Notification): Boolean {
  val answer = ContextCompat.checkSelfPermission(context, Manifest.permission.POST_NOTIFICATIONS)
  if (answer != PackageManager.PERMISSION_GRANTED) return false
  NotificationManagerCompat.from(context).notify(tag, id, draw())
  return true
}
