package expo.modules.tsynapsenative.atwork

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground

private const val SWIPE = "tsynapse.at-work.swipe"
private const val BUTTON = "tsynapse.at-work.button"
private const val BEGUN = "tsynapse.at-work.begun"
private const val UNTIL = "tsynapse.at-work.until"

internal class PutAway : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val leftByItself = System.currentTimeMillis() >= intent.getLongExtra(UNTIL, Long.MAX_VALUE)
    if (leftByItself || !intent.hasExtra(BEGUN)) return
    val begun = intent.getLongExtra(BEGUN, 0)
    inBackground("putting the agents at work away") { Services.of(context).atWork.putAway(begun) }
  }

  companion object {
    fun bySwipe(context: Context, begun: Long, until: Long): PendingIntent =
      intent(context, SWIPE, begun) { putExtra(UNTIL, until) }

    fun byButton(context: Context, begun: Long): PendingIntent = intent(context, BUTTON, begun)

    private fun intent(context: Context, action: String, begun: Long, change: Intent.() -> Unit = {}): PendingIntent {
      val intent = Intent(context, PutAway::class.java).setAction(action).putExtra(BEGUN, begun).apply(change)
      return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }
  }
}
