package expo.modules.tsynapsenative.root

import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.withTimeoutOrNull
import java.io.IOException
import java.util.UUID
import kotlin.concurrent.thread

internal sealed interface ShellReply {
  data object NotBegun : ShellReply

  data class Given(val answer: RootAnswer) : ShellReply
}

internal class ShellSession(private val process: Process) {
  private val token = UUID.randomUUID().toString()
  private val lines = Channel<String>(Channel.UNLIMITED)
  private var lastCode = 0

  @Volatile
  var isUsable = false
    private set

  init {
    thread(isDaemon = true, name = "root-shell") { read() }
  }

  suspend fun open(patienceMillis: Long): RootAnswer? {
    send("trap '' HUP PIPE; echo '$token ready'")
    val isReady = withTimeoutOrNull(patienceMillis) { linesUntil("$token ready") != null } ?: return RootAnswer.Silence
    isUsable = isReady
    return if (isReady) null else RootAnswer.Refused
  }

  suspend fun ask(command: RootCommand): ShellReply {
    isUsable = false
    send("echo '$token begin'; { ${shellCommand(command.words)}; } </dev/null 2>&1; code=\$?; echo; echo \"$token end \$code\"")
    var hasBegun = false
    val answer = withTimeoutOrNull(command.patienceMillis) {
      linesUntil("$token begin") ?: return@withTimeoutOrNull RootAnswer.Broken
      hasBegun = true
      val said = linesUntil("$token end ") ?: return@withTimeoutOrNull RootAnswer.Broken
      RootAnswer.Finished(lastCode, if (said.lastOrNull()?.isEmpty() == true) said.dropLast(1) else said)
    } ?: RootAnswer.Silence
    isUsable = answer is RootAnswer.Finished
    return if (answer == RootAnswer.Broken && !hasBegun) ShellReply.NotBegun else ShellReply.Given(answer)
  }

  fun close() {
    isUsable = false
    process.destroy()
  }

  private suspend fun linesUntil(mark: String): List<String>? {
    val before = mutableListOf<String>()
    for (line in lines) {
      if (line.startsWith(mark)) {
        lastCode = line.removePrefix(mark).trim().toIntOrNull() ?: 0
        return before
      }
      before += line
    }
    return null
  }

  private fun send(line: String) = try {
    process.outputStream.write("$line\n".toByteArray())
    process.outputStream.flush()
  } catch (_: IOException) {
    Unit
  }

  private fun read() {
    try {
      process.inputStream.bufferedReader().forEachLine { lines.trySend(it) }
    } catch (_: IOException) {
      Unit
    } finally {
      lines.close()
    }
  }
}
