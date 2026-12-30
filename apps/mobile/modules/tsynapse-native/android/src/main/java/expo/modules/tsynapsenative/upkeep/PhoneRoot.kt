package expo.modules.tsynapsenative.upkeep

import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.root.RootUse
import expo.modules.tsynapsenative.root.SelfSetup
import expo.modules.tsynapsenative.root.SetupStep
import expo.modules.tsynapsenative.wireless.WirelessAdb
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

internal class PhoneRoot(
  private val access: RootAccess,
  private val memory: RootMemory,
  private val setup: SelfSetup,
  private val adb: WirelessAdb,
  private val listener: ListenerCare,
  private val hideCodes: RootCommand,
  private val codesCanBeHidden: Boolean,
  private val listenForCopies: suspend () -> Unit,
  private val leaveCopies: suspend () -> Unit,
  private val repeat: (Boolean) -> Unit,
) {
  private val turn = Mutex()

  suspend fun use(): RootResult {
    val result = RootResult.of(access.ask())
    if (result == RootResult.DONE) {
      setup.again()
      repeat(true)
    }
    return result
  }

  suspend fun stop(): RootResult {
    val released = adb.release()
    leaveCopies()
    access.stop()
    repeat(false)
    return released
  }

  suspend fun keepUp() = turn.withLock {
    if (access.isOn) {
      setup.check()
      listener.check()
      adb.keepUp()
      listenForCopies()
    }
  }

  suspend fun setUp(step: SetupStep): Boolean = access.isOn && setup.put(step)

  suspend fun sendCodes(enabled: Boolean): RootResult {
    if (!access.isOn) return RootResult.REFUSED
    memory.sendsCodes = enabled
    if (!enabled) return RootResult.of(access.run(hideCodes))
    return when {
      setup.put(SetupStep.CODES) -> RootResult.DONE
      access.isOn -> RootResult.FAILED
      else -> RootResult.REFUSED
    }
  }

  fun keepCodesHere() {
    memory.sendsCodes = false
  }

  fun state(): Map<String, Any?>? {
    val use = access.use
    if (use == RootUse.OFF && !access.isAvailable) return null
    val record = memory.setup
    return mapOf(
      "use" to use.value,
      "sendsCodes" to memory.sendsCodes.takeIf { codesCanBeHidden },
      "leftAlone" to record.leftAlone.map { it.value },
      "failed" to record.failed.keys.map { it.value },
      "done" to memory.done.map { mapOf("deed" to it.deed.value, "at" to it.at.toDouble(), "detail" to it.detail) },
    )
  }
}
