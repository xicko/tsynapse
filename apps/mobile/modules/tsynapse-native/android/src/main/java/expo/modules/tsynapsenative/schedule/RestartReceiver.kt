package expo.modules.tsynapsenative.schedule

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import expo.modules.tsynapsenative.Services

internal class RestartReceiver : BroadcastReceiver() {
  override fun onReceive(context: Context, intent: Intent) {
    if (intent.action !in restarts) return
    val services = Services.of(context)
    if (intent.action == Intent.ACTION_MY_PACKAGE_REPLACED) services.updates.wasReplaced()
    services.startAfterRestart()
  }

  private companion object {
    val restarts = setOf(Intent.ACTION_BOOT_COMPLETED, Intent.ACTION_MY_PACKAGE_REPLACED)
  }
}
