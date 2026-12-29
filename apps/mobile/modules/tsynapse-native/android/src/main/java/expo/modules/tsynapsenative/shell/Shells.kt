package expo.modules.tsynapsenative.shell

import android.content.Context
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.io.File
import java.io.IOException
import java.util.UUID
import kotlin.concurrent.thread

private const val SHELL = "/system/bin/sh"
private const val TIME_TO_LEAVE = 2_000L

internal class Shells(
  private val context: Context,
  private val scope: CoroutineScope,
  private val rootProgram: () -> File? = { null },
  private val noteRoot: () -> Unit = {},
  private val keepAlive: (Context) -> Unit = ShellService::start,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val shells = MutableStateFlow<List<PhoneShell>>(emptyList())

  val open: StateFlow<List<PhoneShell>> = shells.asStateFlow()

  val isAnyOpen: Boolean
    get() = shells.value.isNotEmpty()

  val hasRoot: Boolean
    get() = rootProgram() != null

  fun find(id: String): PhoneShell? = shells.value.find { it.id == id }

  fun start(here: Here, columns: Int, rows: Int): PhoneShell {
    val plan = when (here) {
      Here.APP -> asTheApp()
      Here.ROOT -> withRoot()
    }
    val (master, process) = Pty.start(arrayOf(plan.program), plan.environment(), plan.directory, columns, rows)
    val line = PtyLine(master, process)
    val shell = PhoneShell(UUID.randomUUID().toString(), now(), line, here)
    thread(name = "shell-end", isDaemon = true) { shell.hasExited(line.waitForItsEnd()) }
    begin(shell, whenOver = line::killWhatIsLeft)
    return shell
  }

  fun begin(shell: PhoneShell, whenOver: () -> Unit = {}) {
    shells.update { it + shell }
    try {
      keepAlive(context)
    } catch (refused: IllegalStateException) {
      shell.close()
      throw IOException(refused)
    } finally {
      work(shell, whenOver)
    }
  }

  private fun work(shell: PhoneShell, whenOver: () -> Unit) {
    thread(name = "shell", isDaemon = true) {
      shell.work()
      shells.update { it - shell }
      scope.launch {
        delay(TIME_TO_LEAVE)
        whenOver()
      }
    }
  }

  fun closeAll() = shells.value.forEach(PhoneShell::close)

  private fun asTheApp(): Plan {
    val home = File(context.filesDir, "home").apply { mkdirs() }
    val own = mapOf("HOME" to home.path, "TMPDIR" to context.cacheDir.path)
    return Plan(SHELL, home.path, own + shortPrompt(context.codeCacheDir))
  }

  private fun withRoot(): Plan {
    val program = rootProgram() ?: throw IOException("This phone has no root at the moment.")
    noteRoot()
    return Plan(program.path, directory = "/")
  }

  private class Plan(val program: String, val directory: String, private val own: Map<String, String> = emptyMap()) {
    fun environment(): Array<String> =
      (System.getenv() + own + terminal).map { (name, value) -> "$name=$value" }.toTypedArray()
  }

  private companion object {
    val terminal = mapOf("TERM" to "xterm-256color", "COLORTERM" to "truecolor")
  }
}
