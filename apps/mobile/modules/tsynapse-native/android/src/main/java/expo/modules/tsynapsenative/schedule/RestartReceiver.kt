package expo.modules.tsynapsenative.schedule

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.inBackground

internal class RestartReceiver : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    if (intent.action !in restarts) return
    val isNewVersion = intent.action == Intent.ACTION_MY_PACKAGE_REPLACED
    inBackground("starting again") { Services.of(context).startAfterRestart(isNewVersion) }
  }

  private companion object {
    val restarts = setOf(Intent.ACTION_BOOT_COMPLETED, Intent.ACTION_MY_PACKAGE_REPLACED)
  }
}
