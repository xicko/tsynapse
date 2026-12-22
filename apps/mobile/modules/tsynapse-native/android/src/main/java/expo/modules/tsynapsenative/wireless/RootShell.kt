package expo.modules.tsynapsenative.wireless

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File
import java.io.IOException
import kotlin.concurrent.thread

internal sealed interface RootAnswer {
  data object Refused : RootAnswer

  data object Silence : RootAnswer

  data class Finished(val lines: List<String>) : RootAnswer
}

internal class RootShell(
  private val searchPath: String = System.getenv("PATH").orEmpty(),
  private val patienceMillis: Long = 120_000,
) {
  val isAvailable: Boolean
    get() = find() != null

  suspend fun run(script: ByteArray, words: List<String>): RootAnswer = withContext(Dispatchers.IO) {
    val process = start(words) ?: return@withContext RootAnswer.Refused
    try {
      withTimeoutOrNull(patienceMillis) { talk(process, script) } ?: RootAnswer.Silence
    } finally {
      process.destroy()
    }
  }

  private fun find(): File? = searchPath.split(":").map { File(it, "su") }.find { it.canExecute() }

  private fun start(words: List<String>): Process? {
    val su = find() ?: return null
    val builder = ProcessBuilder(su.path, "-c", shellCommand(listOf("sh", "-s", "--") + words))
    builder.environment().keys.retainAll(setOf("PATH"))
    return try {
      builder.redirectErrorStream(true).start()
    } catch (_: IOException) {
      null
    }
  }

  private suspend fun talk(process: Process, script: ByteArray): RootAnswer {
    val lines = CompletableDeferred<List<String>>()
    thread(isDaemon = true) {
      send(process, script)
      lines.complete(read(process))
    }
    val answer = lines.await()
    return if (SCRIPT_STARTED in answer) RootAnswer.Finished(answer) else RootAnswer.Refused
  }

  private fun send(process: Process, script: ByteArray) = try {
    process.outputStream.use { it.write(script) }
  } catch (_: IOException) {
    Unit
  }

  private fun read(process: Process): List<String> = try {
    process.inputStream.bufferedReader().readLines()
  } catch (_: IOException) {
    emptyList()
  }

  private companion object {
    const val SCRIPT_STARTED = "started"
  }
}
