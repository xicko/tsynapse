package expo.modules.tsynapsenative.shell

import android.content.Context
import expo.modules.kotlin.exception.CodedException
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import java.io.IOException
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicInteger

private const val CHANGED = "onChanged"
private const val OUTPUT = "onOutput"
private const val REPLACED = "onReplaced"
private const val ENDED = "onEnded"

private class NoShellException(cause: IOException) :
  CodedException("ERR_NO_SHELL", "Android did not start the shell.", cause)

class ShellModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val shells: Shells
    get() = Services.of(context).shells

  private val numbers = AtomicInteger()
  private val joined = ConcurrentHashMap<Int, Joined>()
  private var watching: Job? = null

  override fun definition() = ModuleDefinition {
    Name("TsynapseShell")

    Events(CHANGED, OUTPUT, REPLACED, ENDED)

    OnStartObserving(CHANGED) { watch() }
    OnStopObserving(CHANGED) { stopWatching() }
    OnDestroy {
      stopWatching()
      joined.keys.forEach(::leave)
    }

    Function("list") { shells.open.value.map { it.toMap() } }

    Function("hasRoot") { shells.hasRoot }

    AsyncFunction("open") { here: String, columns: Int, rows: Int ->
      try {
        shells.start(Here.of(here), columns, rows).toMap()
      } catch (failure: IOException) {
        throw NoShellException(failure)
      }
    }

    AsyncFunction("close") { id: String -> shells.find(id)?.close() }

    Function("join") { id: String -> shells.find(id)?.let(::join) }

    Function("leave") { viewer: Int -> leave(viewer) }

    Function("acknowledge") { viewer: Int, count: Int ->
      joined[viewer]?.let { it.shell.acknowledge(it, count.toLong()) }
    }

    Function("type") { viewer: Int, bytes: ByteArray -> joined[viewer]?.shell?.type(bytes) }

    Function("resize") { viewer: Int, columns: Int, rows: Int -> joined[viewer]?.shell?.resize(columns, rows) }
  }

  private fun join(shell: PhoneShell): Map<String, Any>? {
    val viewer = Joined(numbers.incrementAndGet(), shell)
    joined[viewer.number] = viewer
    val replay = shell.join(viewer)
    if (replay == null) {
      joined.remove(viewer.number)
      return null
    }
    return mapOf(
      "viewer" to viewer.number,
      "output" to replay.output,
      "seen" to replay.seen,
      "isComplete" to replay.isComplete,
      "modes" to replay.modes,
      "skipped" to replay.skipped,
    )
  }

  private fun leave(number: Int) {
    joined.remove(number)?.let { it.shell.leave(it) }
  }

  private fun PhoneShell.toMap() = mapOf("id" to id, "openedAt" to openedAt, "here" to here.value)

  @Synchronized
  private fun watch() {
    if (watching?.isActive == true) return
    val all = shells
    watching = appContext.backgroundCoroutineScope.launch {
      all.open.collect { sendEvent(CHANGED, emptyMap<String, Any>()) }
    }
  }

  @Synchronized
  private fun stopWatching() {
    watching?.cancel()
    watching = null
  }

  private inner class Joined(val number: Int, val shell: PhoneShell) : ShellViewer {
    override fun shown(output: ByteArray) = sendEvent(OUTPUT, mapOf("viewer" to number, "output" to output))

    override fun replaced() {
      joined.remove(number)
      sendEvent(REPLACED, mapOf("viewer" to number))
    }

    override fun ended(exitCode: Int?) {
      joined.remove(number)
      sendEvent(ENDED, mapOf("viewer" to number, "exitCode" to exitCode))
    }
  }
}
