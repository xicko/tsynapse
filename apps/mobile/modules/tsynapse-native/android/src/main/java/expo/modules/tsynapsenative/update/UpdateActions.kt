package expo.modules.tsynapsenative.update

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services

private const val RELEASE = "release"
private const val SHA256 = "sha256"

internal enum class UpdateAction {
  NOW,
  LATER,
  ;

  private val key: String
    get() = "expo.modules.tsynapsenative.update.$name"

  fun intent(context: Context, offer: OfferedApp): PendingIntent {
    val intent = Intent(context, UpdateActions::class.java)
      .setAction(key)
      .putExtra(RELEASE, offer.release)
      .putExtra(SHA256, offer.sha256)
    val flags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    return PendingIntent.getBroadcast(context, 0, intent, flags)
  }

  companion object {
    fun of(intent: Intent): UpdateAction? = entries.find { it.key == intent.action }
  }
}

internal class UpdateActions : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val updates = Services.of(context).updates
    when (UpdateAction.of(intent) ?: return) {
      UpdateAction.NOW -> updates.installFromNotice(intent.getStringExtra(RELEASE).orEmpty())
      UpdateAction.LATER -> updates.putOff(intent.getStringExtra(SHA256).orEmpty())
    }
  }
}
