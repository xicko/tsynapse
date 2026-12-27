package expo.modules.tsynapsenative.connection

import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.storage.ServiceSettings
import java.io.File
import java.util.concurrent.TimeUnit

private const val MOST_DOUBLINGS = 4
private val shortestPause = TimeUnit.MINUTES.toMillis(30)
private val untilNextReading = TimeUnit.DAYS.toMillis(1)

internal interface Rescue {
  suspend fun hubAnswered(hubUrl: String)

  suspend fun start(): Boolean

  fun helped()
}

internal class TailscaleRescue(
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val tailnet: TailnetLink,
  private val root: RootAccess,
  private val memory: RootMemory,
  private val tailscale: AppOnPhone,
  private val hasInternet: () -> Boolean,
  private val answers: suspend (address: String) -> Boolean,
  private val modules: File = File("/data/adb/modules"),
  private val now: () -> Long = System::currentTimeMillis,
) : Rescue {
  override suspend fun hubAnswered(hubUrl: String) {
    val isModule = tailnet.isKeptUpByModule()
    if (!root.isOn || !(isModule || tailnet.isKeptUp())) return
    val before = settings.rescue
    val isRecent = now() - before.readAt in 0..<untilNextReading
    val computers = if (isRecent) null else hub.read(hubUrl, "devices")?.let(::computersIn)
    val known = if (computers == null) before else before.copy(computers = computers, readAt = now())
    val after = known.copy(inVain = 0, isModule = isModule)
    if (after != before && settings.hubUrl == hubUrl) settings.rescue = after
  }

  override suspend fun start(): Boolean {
    val before = settings.rescue
    val isTooSoon = now() - before.lookedAt in 0..<pauseAfter(before.inVain)
    if (isTooSoon || !root.isOn || !tailnet.isWanted || !hasInternet()) return false
    settings.rescue = before.copy(lookedAt = now())
    val onlyTheHubIsAway = tailnet.isUp && before.computers.any { answers(it) }
    if (onlyTheHubIsAway || !tailnet.isWanted) return false
    settings.rescue = before.copy(lookedAt = now(), inVain = before.inVain + 1)
    return RootResult.of(root.run(commandToStart())) == RootResult.DONE
  }

  override fun helped() {
    memory.note(RootDeed.TAILSCALE_STARTED)
  }

  private fun commandToStart(): RootCommand =
    if (tailnet.isOfModule) {
      RootCommand.startModuleAgain(modules, isUp = tailnet.isUp)
    } else {
      RootCommand.startAgain(tailscale, Tailscale.CONNECT)
    }

  private fun pauseAfter(inVain: Int): Long = shortestPause shl inVain.coerceAtMost(MOST_DOUBLINGS)
}
