package expo.modules.tsynapsenative.wireless

import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext

internal data class WirelessAdbState(
  val access: PortAccess,
  val afterRestart: String,
  val otherModule: Boolean,
) {
  fun toMap(): Map<String, Any> = mapOf(
    "port" to WirelessAdb.PORT,
    "access" to access.value,
    "afterRestart" to afterRestart,
    "otherModule" to otherModule,
  )
}

internal class WirelessAdb(
  private val settings: ServiceSettings,
  private val root: RootShell,
  private val module: BootModule,
  private val tailnetAddress: () -> String?,
  private val lookAtPort: () -> PortAccess = { PortAccess.of(PORT) },
) {
  private val turn = Mutex()

  suspend fun state(): WirelessAdbState? = withContext(Dispatchers.IO) {
    if (root.isAvailable) WirelessAdbState(lookAtPort(), afterRestart(), settings.otherModuleOpensPort) else null
  }

  suspend fun open(): RootResult = inTurn {
    val address = tailnetAddress() ?: return@inTurn RootResult.NO_TAILNET
    val result = ask("open", address)
    if (result != RootResult.DONE || lookAtPort() == PortAccess.TAILNET) return@inTurn result
    ask("close")
    RootResult.NOT_LIMITED
  }

  suspend fun close(): RootResult = inTurn { ask("close") }

  suspend fun keepAfterRestart(): RootResult = inTurn {
    val address = tailnetAddress() ?: return@inTurn RootResult.NO_TAILNET
    val result = module.asFile { ask("keep", address, it.path, BootModule.SHA256) }
    if (result == RootResult.DONE) settings.keptModule = BootModule.SHA256
    result ?: RootResult.WRONG_MODULE
  }

  suspend fun forgetAfterRestart(): RootResult = inTurn { ask("forget") }

  private suspend fun inTurn(change: suspend () -> RootResult): RootResult =
    withContext(Dispatchers.IO) { turn.withLock { change() } }

  private suspend fun ask(vararg words: String): RootResult {
    val script = module.script() ?: return RootResult.WRONG_MODULE
    return when (val answer = root.run(script, words.toList())) {
      RootAnswer.Refused -> RootResult.REFUSED
      RootAnswer.Silence -> RootResult.NO_ANSWER
      is RootAnswer.Finished -> read(answer.lines)
    }
  }

  private fun read(lines: List<String>): RootResult {
    val facts = lines.filter { "=" in it }.associate { it.substringBefore("=") to it.substringAfter("=") }
    val result = facts["result"] ?: return RootResult.FAILED
    settings.hasMagisk = facts["magisk"] == "yes"
    settings.otherModuleOpensPort = facts["other-module"] == "yes"
    settings.keptModule = if (facts["kept"] == "yes") settings.keptModule ?: UNKNOWN_MODULE else null
    return RootResult.of(result)
  }

  private fun afterRestart(): String = when {
    !settings.hasMagisk -> "unavailable"
    settings.keptModule == null -> "off"
    settings.keptModule == BootModule.SHA256 -> "on"
    else -> "outdated"
  }

  companion object {
    const val PORT = 5555
    private const val UNKNOWN_MODULE = "unknown"
  }
}
