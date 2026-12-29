package expo.modules.tsynapsenative.shell

import okio.Buffer

internal const val WINDOW = 256 * 1024
private const val ONE_READ = 16 * 1024
private const val ONE_WRITE = 4 * 1024L

internal interface ShellViewer {
  fun shown(output: ByteArray)

  fun replaced()

  fun ended(exitCode: Int?)
}

internal class PhoneShell(
  val id: String,
  val openedAt: Long,
  private val line: ShellLine,
  val here: Here = Here.APP,
) {
  private val kept = KeptOutput(WINDOW)
  private val typed = Buffer()
  private var viewer: ShellViewer? = null
  private var onItsWay = 0L
  private var exitCode: Int? = null
  private var isClosed = false
  private var isOver = false

  @Synchronized
  fun join(next: ShellViewer): Replay? {
    if (isOver) return null
    viewer?.replaced()
    viewer = next
    return kept.replay().also {
      kept.allIsSeen()
      onItsWay = it.output.size.toLong()
      line.wake()
    }
  }

  @Synchronized
  fun leave(gone: ShellViewer) {
    if (viewer !== gone) return
    viewer = null
    line.wake()
  }

  @Synchronized
  fun acknowledge(by: ShellViewer, count: Long) {
    if (viewer !== by) return
    onItsWay = (onItsWay - count).coerceAtLeast(0)
    line.wake()
  }

  @Synchronized
  fun type(bytes: ByteArray) {
    if (isClosed || exitCode != null) return
    typed.write(bytes)
    line.wake()
  }

  fun resize(columns: Int, rows: Int) = line.resize(columns, rows)

  @Synchronized
  fun close() {
    if (isClosed) return
    isClosed = true
    if (exitCode == null) line.hangUp()
    line.wake()
  }

  @Synchronized
  fun hasExited(code: Int) {
    exitCode = code
    line.wake()
  }

  fun work() {
    val room = ByteArray(ONE_READ)
    var isEmpty = false
    while (true) {
      val turn = nextTurn(isEmpty) ?: break
      val ready = line.await(turn.reads, turn.writes, turn.waits)
      if (ready.toWrite) writeSome()
      if (ready.toRead) {
        val count = line.read(room)
        if (count < 0) isEmpty = true else show(room, count)
      } else if (turn.reads && !turn.waits && !ready.isWoken) {
        isEmpty = true
      }
    }
    finish()
  }

  @Synchronized
  private fun nextTurn(isEmpty: Boolean): Turn? {
    val hasExited = exitCode != null
    if (isClosed || (hasExited && isEmpty)) return null
    val reads = !isEmpty && (viewer == null || onItsWay < WINDOW)
    return Turn(reads, writes = !isEmpty && !hasExited && typed.size > 0, waits = !hasExited || !reads)
  }

  @Synchronized
  private fun show(room: ByteArray, count: Int) {
    if (count == 0) return
    kept.add(room, count)
    viewer?.let {
      kept.allIsSeen()
      onItsWay += count
      it.shown(room.copyOf(count))
    }
  }

  @Synchronized
  private fun writeSome() {
    val next = typed.peek().readByteArray(minOf(typed.size, ONE_WRITE))
    typed.skip(line.write(next).toLong())
  }

  @Synchronized
  private fun finish() {
    isOver = true
    viewer?.ended(if (isClosed) null else exitCode)
    viewer = null
    line.release()
  }

  private data class Turn(val reads: Boolean, val writes: Boolean, val waits: Boolean)
}
