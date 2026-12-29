package expo.modules.tsynapsenative.explorer

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services

private const val IDS = "ids"

internal class StopJobs : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val jobs = Services.of(context).explorerJobs
    intent.getStringArrayExtra(IDS).orEmpty().forEach(jobs::stopIfThere)
  }

  companion object {
    fun intent(context: Context, ids: List<String>): PendingIntent {
      val intent = Intent(context, StopJobs::class.java).putExtra(IDS, ids.toTypedArray())
      return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }
  }
}
