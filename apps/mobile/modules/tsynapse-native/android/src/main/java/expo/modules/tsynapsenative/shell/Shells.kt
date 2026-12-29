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
  private val keepAlive: (Context) -> Unit = ShellService::start,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val shells = MutableStateFlow<List<PhoneShell>>(emptyList())

  val open: StateFlow<List<PhoneShell>> = shells.asStateFlow()

  val isAnyOpen: Boolean
    get() = shells.value.isNotEmpty()

  fun find(id: String): PhoneShell? = shells.value.find { it.id == id }

  fun start(columns: Int, rows: Int): PhoneShell {
    val home = File(context.filesDir, "home").apply { mkdirs() }
    val (master, process) = Pty.start(arrayOf(SHELL), environment(home), home.path, columns, rows)
    val line = PtyLine(master, process)
    val shell = PhoneShell(UUID.randomUUID().toString(), now(), line)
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

  private fun environment(home: File): Array<String> {
    val own = mapOf(
      "HOME" to home.path,
      "TMPDIR" to context.cacheDir.path,
      "TERM" to "xterm-256color",
      "COLORTERM" to "truecolor",
    )
    return (System.getenv() + own).map { (name, value) -> "$name=$value" }.toTypedArray()
  }
}
