package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import java.io.File

internal data class WirelessAdbState(
  val port: SeenPort,
  val afterRestart: String,
  val otherModule: Boolean,
) {
  fun toMap(): Map<String, Any> = mapOf(
    "port" to port.number,
    "access" to port.access.value,
    "afterRestart" to afterRestart,
    "otherModule" to otherModule,
  )
}

private data class RootFacts(val hasMagisk: Boolean, val module: String?, val otherModule: Boolean)

internal class WirelessAdb(
  private val settings: ServiceSettings,
  private val root: RootShell,
  private val module: BootModule,
  private val wish: File,
  private val tailnetAddress: () -> String?,
  private val look: () -> SeenPort,
  private val watch: PortWatch,
  private val changed: () -> Unit,
) {
  private val turn = Mutex()

  @Volatile
  private var facts: RootFacts? = null

  suspend fun state(): WirelessAdbState? = withContext(Dispatchers.IO) {
    if (root.isAvailable) WirelessAdbState(look(), afterRestart(), facts?.otherModule == true) else null
  }

  suspend fun askRoot(): RootResult = inTurn { ask("look") }

  suspend fun verify(port: Int): RootResult = inTurn { ask("verify", port.toString()) }

  suspend fun open(port: Int): RootResult = inTurn {
    val address = tailnetAddress() ?: return@inTurn RootResult.NO_TAILNET
    val result = ask("open", address, port.toString())
    if (result == RootResult.DONE && look().access != PortAccess.TAILNET) return@inTurn closeUnlimited()
    if (result == RootResult.DONE || result == RootResult.NO_ANSWER) watch.start()
    result
  }

  suspend fun close(): RootResult = inTurn {
    ask("close").also { if (it == RootResult.DONE) watch.stop() }
  }

  suspend fun keepAfterRestart(port: Int): RootResult = inTurn {
    val address = tailnetAddress() ?: return@inTurn RootResult.NO_TAILNET
    val isNew = wish.createNewFile()
    val result = module.asFile { ask("keep", address, port.toString(), it.path, BootModule.SHA256, wish.path) }
      ?: RootResult.WRONG_MODULE
    if (isNew && result in nothingRan) wish.delete()
    result
  }

  suspend fun forgetAfterRestart(): RootResult = inTurn {
    wish.delete()
    ask("forget").let { if (it == RootResult.REFUSED) RootResult.DONE else it }
  }

  private suspend fun closeUnlimited(): RootResult =
    if (ask("close") == RootResult.DONE) RootResult.NOT_LIMITED else RootResult.STILL_OPEN

  private suspend fun inTurn(change: suspend () -> RootResult): RootResult =
    withContext(Dispatchers.IO) { turn.withLock { change() }.also { if (it == RootResult.DONE) changed() } }

  private suspend fun ask(vararg words: String): RootResult {
    val script = module.script() ?: return RootResult.WRONG_MODULE
    return when (val answer = root.run(script, words.toList())) {
      RootAnswer.Refused -> RootResult.REFUSED
      RootAnswer.Silence -> RootResult.NO_ANSWER
      is RootAnswer.Finished -> read(answer.lines)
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
