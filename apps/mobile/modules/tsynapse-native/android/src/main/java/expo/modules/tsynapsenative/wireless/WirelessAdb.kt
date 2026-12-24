package expo.modules.tsynapsenative.wireless

import android.os.SystemClock
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootAnswer
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import java.io.File
import java.util.concurrent.TimeUnit

private val betweenTries = TimeUnit.HOURS.toMillis(1)

internal data class WirelessAdbState(
  val port: SeenPort,
  val afterRestart: String,
  val otherModule: Boolean,
  val isKeptOpen: Boolean,
) {
  fun toMap(): Map<String, Any> = mapOf(
    "port" to port.number,
    "access" to port.access.value,
    "afterRestart" to afterRestart,
    "otherModule" to otherModule,
    "keptOpen" to isKeptOpen,
  )
}

private data class RootFacts(val hasMagisk: Boolean, val module: String?, val otherModule: Boolean)

internal class WirelessAdb(
  private val settings: ServiceSettings,
  private val memory: AdbMemory,
  private val root: RootAccess,
  private val module: BootModule,
  private val wish: File,
  private val tailnetAddress: () -> String?,
  private val look: () -> SeenPort,
  private val watch: PortWatch,
  private val changed: () -> Unit,
  private val note: (RootDeed, String?) -> Unit,
  private val debuggingIsOff: () -> Boolean = { false },
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  private val turn = Mutex()

  @Volatile
  private var facts: RootFacts? = null

  private var failedAt: Long? = null

  suspend fun state(): WirelessAdbState? = withContext(Dispatchers.IO) {
    if (!root.isAvailable) return@withContext null
    WirelessAdbState(look(), afterRestart(), facts?.otherModule == true, wanted() != null)
  }

  suspend fun askRoot(): RootResult = inTurn { ask("look") }

  suspend fun verify(port: Int): RootResult = inTurn { ask("verify", port.toString()) }

  suspend fun open(port: Int): RootResult = inTurn {
    val address = tailnetAddress() ?: return@inTurn RootResult.NO_TAILNET
    val result = openLimited(WantedAdb(port, address))
    if (result == RootResult.DONE) keepAfterRestart(WantedAdb(port, address))
    result
  }

  suspend fun close(): RootResult = inTurn { closeForGood() }

  suspend fun release(): RootResult = inTurn {
    if (memory.wanted == null && !wish.exists()) RootResult.DONE else closeForGood()
  }

  suspend fun keepUp() = withContext(Dispatchers.IO) {
    if (turn.withLock { keepOpen() }) changed()
  }

  private suspend fun keepOpen(): Boolean {
    val before = wanted() ?: return false
    val wanted = before.copy(address = tailnetAddress() ?: return false)
    if (!root.isOn) return false
    val isRight = before == wanted && look() == SeenPort(wanted.port, PortAccess.TAILNET)
    if (!isRight && !openAgain(wanted)) return false
    if (memory.checkedModule != BootModule.SHA256) keepAfterRestart(wanted)
    return !isRight
  }

  private fun wanted(): WantedAdb? = memory.wanted ?: keptByAnEarlierVersion()

  private fun keptByAnEarlierVersion(): WantedAdb? {
    if (!wish.exists()) return null
    val port = look().takeIf { it.access == PortAccess.TAILNET } ?: return null
    return WantedAdb(port.number, address = "")
  }

  private suspend fun openAgain(wanted: WantedAdb): Boolean {
    if (debuggingIsOff() || failedAt.let { it != null && uptime() - it < betweenTries }) return false
    val isOpen = openLimited(wanted) == RootResult.DONE
    failedAt = if (isOpen) null else uptime()
    return isOpen
  }

  private suspend fun openLimited(wanted: WantedAdb): RootResult {
    val result = ask("open", wanted.address, wanted.port.toString())
    if (result == RootResult.DONE && look().access != PortAccess.TAILNET) return closeUnlimited()
    if (result == RootResult.DONE || result == RootResult.NO_ANSWER) watch.start()
    if (result == RootResult.DONE) {
      memory.wanted = wanted
      note(RootDeed.ADB_OPENED, wanted.port.toString())
    }
    return result
  }

  private suspend fun keepAfterRestart(wanted: WantedAdb) {
    val known = facts ?: factsFromRoot() ?: return
    if (known.module != BootModule.SHA256 && known.hasMagisk && !known.otherModule) install(wanted)
    memory.checkedModule = BootModule.SHA256
  }

  private suspend fun factsFromRoot(): RootFacts? {
    ask("look")
    return facts
  }

  private suspend fun install(wanted: WantedAdb) {
    val isNew = wish.createNewFile()
    val result = module.asFile {
      ask("keep", wanted.address, wanted.port.toString(), it.path, BootModule.SHA256, wish.path)
    } ?: RootResult.WRONG_MODULE
    if (isNew && result in nothingRan) wish.delete()
    if (result == RootResult.DONE) note(RootDeed.MODULE_INSTALLED, null)
  }

  private suspend fun closeForGood(): RootResult {
    val port = look().number
    memory.wanted = null
    wish.delete()
    val result = ask("close")
    if (result == RootResult.DONE) {
      watch.stop()
      note(RootDeed.ADB_CLOSED, port.toString())
    }
    return result
  }

  private suspend fun closeUnlimited(): RootResult =
    if (ask("close") == RootResult.DONE) RootResult.NOT_LIMITED else RootResult.STILL_OPEN

  private suspend fun inTurn(change: suspend () -> RootResult): RootResult =
    withContext(Dispatchers.IO) { turn.withLock { change() }.also { if (it == RootResult.DONE) changed() } }

  private suspend fun ask(vararg words: String): RootResult {
    val script = module.script() ?: return RootResult.WRONG_MODULE
    return when (val answer = root.run(RootCommand.wirelessAdb(script, words.toList()))) {
      is RootAnswer.Finished -> read(answer.lines)
      else -> RootResult.of(answer)
    }
  }

  private fun read(lines: List<String>): RootResult {
    val found = lines.filter { "=" in it }.associate { it.substringBefore("=") to it.substringAfter("=") }
    val result = found["result"] ?: return RootResult.FAILED
    facts = RootFacts(found["magisk"] == "yes", found["kept"], found["other-module"] == "yes")
    if (found["kept"] == null) wish.delete()
    found["port"]?.toIntOrNull()?.let(settings::rememberAdbPort)
    return RootResult.of(result)
  }

  private fun afterRestart(): String {
    val known = facts ?: return "unknown"
    return when {
      !known.hasMagisk -> "unavailable"
      known.module == null || !wish.exists() -> "off"
      known.module == BootModule.SHA256 -> "on"
      else -> "outdated"
    }
  }

  private companion object {
    val nothingRan = setOf(RootResult.REFUSED, RootResult.WRONG_MODULE)
  }
}
