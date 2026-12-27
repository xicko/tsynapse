package expo.modules.tsynapsenative.connection

import android.content.Context
import android.content.Intent

private const val CONNECT = "com.tailscale.ipn.CONNECT_VPN"
private const val DISCONNECT = "com.tailscale.ipn.DISCONNECT_VPN"

internal class Tailscale(private val context: Context) {
  val isInstalled: Boolean
    get() = openIntent() != null

  fun open(): Boolean {
    val intent = openIntent() ?: return false
    context.startActivity(intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
    return true
  }

  fun connect() = send(CONNECT)

  fun disconnect() = send(DISCONNECT)

  private fun openIntent(): Intent? = context.packageManager.getLaunchIntentForPackage(PACKAGE)

  private fun send(action: String) {
    context.sendBroadcast(Intent(action).setPackage(PACKAGE).addFlags(Intent.FLAG_INCLUDE_STOPPED_PACKAGES))
  }

  companion object {
    const val PACKAGE = "com.tailscale.ipn"
  }
}
