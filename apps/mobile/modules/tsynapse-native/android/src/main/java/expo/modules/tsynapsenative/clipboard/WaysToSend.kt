package expo.modules.tsynapsenative.clipboard

import android.content.ComponentName
import android.content.Context
import android.content.pm.PackageManager.COMPONENT_ENABLED_STATE_DEFAULT
import android.content.pm.PackageManager.COMPONENT_ENABLED_STATE_ENABLED
import android.content.pm.PackageManager.DONT_KILL_APP
import expo.modules.tsynapsenative.storage.ServiceSettings

internal class WaysToSend(private val context: Context, private val settings: ServiceSettings) {
  val areOffered: Boolean
    get() = stateOf(ComponentName(context, CopyToOthers::class.java)) == COMPONENT_ENABLED_STATE_ENABLED

  fun offer(isShared: Boolean) {
    if (!isShared) settings.hasSendTile = false
    val wanted = if (isShared) COMPONENT_ENABLED_STATE_ENABLED else COMPONENT_ENABLED_STATE_DEFAULT
    listOf(CopyToOthers::class.java, SendTile::class.java).map { ComponentName(context, it) }.forEach {
      if (stateOf(it) == wanted) return@forEach
      context.packageManager.setComponentEnabledSetting(it, wanted, DONT_KILL_APP)
    }
  }

  private fun stateOf(component: ComponentName) = context.packageManager.getComponentEnabledSetting(component)
}
