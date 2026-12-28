package expo.modules.tsynapsenative.connection

import android.content.Context
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.storage.ServiceSettings

internal class HubConnection(
  context: Context,
  settings: ServiceSettings,
  hub: HubLink,
  tailnet: TailnetLink,
  root: RootAccess,
  rootMemory: RootMemory,
  thisApp: AppOnPhone,
  hasInternet: () -> Boolean,
  lookForTheHub: (inSeconds: Long) -> Unit,
) {
  private val notice = ConnectionNotice(context)
  private val rescue = TailscaleRescue(
    settings = settings,
    hub = hub,
    tailnet = tailnet,
    root = root,
    memory = rootMemory,
    tailscale = AppOnPhone(Tailscale.PACKAGE, thisApp.uid),
    hasInternet = hasInternet,
    answers = ::answersOnTailnet,
  )
  val watch = HubWatch(settings, hub, tailnet::connectUnlessUnwanted, notice, rescue)
  val earlyLook = EarlyLook(tailnet, lookForTheHub)

  fun hubChanged() = notice.hide()
}
