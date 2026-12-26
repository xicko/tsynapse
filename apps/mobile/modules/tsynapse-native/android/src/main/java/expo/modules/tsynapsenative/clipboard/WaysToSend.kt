package expo.modules.tsynapsenative.clipboard

import android.content.ComponentName
import android.content.Context
import android.content.pm.PackageManager.COMPONENT_ENABLED_STATE_DEFAULT
import android.content.pm.PackageManager.COMPONENT_ENABLED_STATE_ENABLED
import android.content.pm.PackageManager.DONT_KILL_APP
import expo.modules.tsynapsenative.storage.ServiceSettings

internal class WaysToSend(private val context: Context, private val settings: ServiceSettings) {
  fun offer(isShared: Boolean) {
    if (!isShared) settings.hasSendTile = false
    val wanted = if (isShared) COMPONENT_ENABLED_STATE_ENABLED else COMPONENT_ENABLED_STATE_DEFAULT
    listOf(CopyToOthers::class.java, SendTile::class.java).map { ComponentName(context, it) }.forEach {
      if (context.packageManager.getComponentEnabledSetting(it) == wanted) return@forEach
      context.packageManager.setComponentEnabledSetting(it, wanted, DONT_KILL_APP)
    }
  }
}
