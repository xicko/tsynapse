package expo.modules.tsynapsenative.root

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import java.io.File
import java.io.IOException

private val toRunAndroidPrograms = setOf(
  "PATH",
  "ANDROID_ROOT",
  "ANDROID_ART_ROOT",
  "ANDROID_I18N_ROOT",
  "ANDROID_TZDATA_ROOT",
  "BOOTCLASSPATH",
  "DEX2OATBOOTCLASSPATH",
)

internal sealed interface RootAnswer {
  data object Refused : RootAnswer

  data object Silence : RootAnswer

  data object Broken : RootAnswer

  data class Finished(val code: Int, val lines: List<String>) : RootAnswer
}

internal class RootShell(
  private val scope: CoroutineScope,
  private val searchPath: String = System.getenv("PATH").orEmpty(),
  private val environment: Map<String, String> = System.getenv(),
  private val questionMillis: Long = 60_000,
  private val quietMillis: Long = 60_000,
) {
  private val turn = Mutex()
  private var session: ShellSession? = null
  private var closing: Job? = null

  val program: File?
    get() = searchPath.split(":").map { File(it, "su") }.find { it.canExecute() }

  val isAvailable: Boolean
    get() = program != null

  suspend fun run(command: RootCommand): RootAnswer = turn.inTurn {
    try {
      askOpenSession(command) ?: askNewSession(command)
    } finally {
      if (session?.isUsable != true) end()
      closeWhenQuiet()
    }
  }

  suspend fun close() = turn.inTurn { end() }

  private suspend fun askOpenSession(command: RootCommand): RootAnswer? =
    when (val reply = session?.takeIf { it.isUsable }?.ask(command)) {
      null, ShellReply.NotBegun -> null
      is ShellReply.Given -> reply.answer
    }

  private suspend fun askNewSession(command: RootCommand): RootAnswer {
    end()
    val fresh = start()?.let(::ShellSession) ?: return RootAnswer.Refused
    session = fresh
    fresh.open(questionMillis)?.let { return it }
    return when (val reply = fresh.ask(command)) {
      ShellReply.NotBegun -> RootAnswer.Broken
      is ShellReply.Given -> reply.answer
    }
  }

  private fun closeWhenQuiet() {
    closing?.cancel()
    closing = scope.launch {
      delay(quietMillis)
      close()
    }
  }

  private fun end() {
    session?.close()
    session = null
  }

  private fun start(): Process? {
    val builder = ProcessBuilder((program ?: return null).path)
    builder.environment().clear()
    builder.environment().putAll(environment.filterKeys { it in toRunAndroidPrograms })
    return try {
      builder.redirectErrorStream(true).start()
    } catch (_: IOException) {
      null
    }
  }
}
