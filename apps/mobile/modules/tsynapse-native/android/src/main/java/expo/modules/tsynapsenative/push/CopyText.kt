package expo.modules.tsynapsenative.push

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.PersistableBundle
import android.widget.Toast
import androidx.core.app.NotificationCompat
import expo.modules.tsynapsenative.R

private const val TEXT = "tsynapse.copy-text"
private const val IS_CODE = "tsynapse.copy-is-code"
private const val IS_SENSITIVE = "android.content.extra.IS_SENSITIVE"

internal fun copyAction(context: Context, message: PushedMessage): NotificationCompat.Action? {
  val copyable = message.copyable ?: return null
  val label = when {
    copyable.isCode -> context.getString(R.string.tsynapse_copy_code, copyable.text)
    else -> context.getString(R.string.tsynapse_copy)
  }
  val intent = Intent(context, CopyText::class.java)
    .setData(Uri.fromParts("message", message.key, null))
    .putExtra(TEXT, copyable.text)
    .putExtra(IS_CODE, copyable.isCode)
    .whenRead(message)
  val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
  return NotificationCompat.Action.Builder(0, label, PendingIntent.getBroadcast(context, 0, intent, flags))
    .setAuthenticationRequired(true)
    .build()
}

internal class CopyText : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val text = intent.getStringExtra(TEXT) ?: return
    val clip = ClipData.newPlainText(context.getString(R.string.tsynapse_copied), text)
    clip.description.extras = PersistableBundle().apply { putBoolean(IS_SENSITIVE, intent.getBooleanExtra(IS_CODE, false)) }
    context.getSystemService(ClipboardManager::class.java).setPrimaryClip(clip)
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
      Toast.makeText(context, R.string.tsynapse_copied, Toast.LENGTH_SHORT).show()
    }
    intent.data?.schemeSpecificPart?.let(MessageShade(context)::remove)
    tellWhatWasRead(context, intent)
  }
}
