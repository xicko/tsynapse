package expo.modules.tsynapsenative.connection

import expo.modules.tsynapsenative.hub.TailscaleTunnel
import expo.modules.tsynapsenative.storage.ServiceSettings
import java.util.concurrent.CopyOnWriteArraySet

internal enum class TailnetState(val value: String) {
  OK("ok"),
  OFF("off"),
  OFF_WITHOUT_APP("off-without-app"),
}

internal class TailnetLink(
  private val settings: ServiceSettings,
  private val tunnel: TailscaleTunnel,
  private val tailscale: Tailscale,
) {
  val listeners = CopyOnWriteArraySet<() -> Unit>()

  fun state(): TailnetState = when {
    !settings.hubIsOnTailnet || tunnel.isUp -> TailnetState.OK
    tailscale.isInstalled -> TailnetState.OFF
    else -> TailnetState.OFF_WITHOUT_APP
  }

  val isUp: Boolean
    get() = tunnel.isUp

  val isWanted: Boolean
    get() = isKept && (tailscale.isInstalled || isOfModule) && !settings.tailnetLeftOff && !tunnel.otherVpnIsActive

  val isOfModule: Boolean
    get() = !tailscale.isInstalled && settings.rescue.isModule

  private val isKept: Boolean
    get() = settings.connectionServiceEnabled && settings.hubIsOnTailnet

  fun isKeptUp(): Boolean = isKept && tailscale.isInstalled

  fun isKeptUpByModule(): Boolean = isKept && !tailscale.isInstalled && tunnel.isUpWithoutApp

  fun connect() {
    settings.tailnetLeftOff = false
    tailscale.connect()
  }

  fun disconnect() {
    settings.tailnetLeftOff = true
    tailscale.disconnect()
  }

  fun connectUnlessUnwanted() {
    if (!settings.tailnetLeftOff && !tunnel.otherVpnIsActive) tailscale.connect()
  }

  fun connectIfOff() {
    if (settings.connectionServiceEnabled && state() == TailnetState.OFF) connectUnlessUnwanted()
  }

  fun cameUp() {
    settings.tailnetLeftOff = false
  }

  fun changed() = listeners.forEach { it() }
}
