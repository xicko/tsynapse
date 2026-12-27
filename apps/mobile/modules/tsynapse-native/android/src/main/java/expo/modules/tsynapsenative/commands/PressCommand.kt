package expo.modules.tsynapsenative.commands

import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.net.Uri
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground

internal class PressCommand : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    val commandId = intent.data?.lastPathSegment ?: return
    inBackground("running a command") {
      val services = Services.of(context)
      services.commands.pressInWidget(commandId)
      services.widgets.refreshSoon()
    }
  }
}

internal fun pressIntent(context: Context, commandId: String): PendingIntent {
  val address = Uri.Builder().scheme("tsynapse-press").authority(COMMAND).appendPath(commandId).build()
  val intent = Intent(context, PressCommand::class.java).setData(address)
  return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
}
