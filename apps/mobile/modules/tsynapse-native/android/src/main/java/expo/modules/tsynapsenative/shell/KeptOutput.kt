package expo.modules.tsynapsenative.shell

import okio.Buffer
import okio.ByteString.Companion.encodeUtf8

private const val ESCAPE = 0x1b.toByte()
private const val NEWLINE = '\n'.code.toByte()
private val letters = (('A'..'Z') + ('a'..'z')).joinToString("").encodeUtf8()

internal class Replay(
  val output: ByteArray,
  val seen: Int,
  val isComplete: Boolean,
  val modes: String,
  val skipped: Long,
)

internal class KeptOutput(private val most: Int) {
  private val kept = Buffer()
  private val before = ScreenModes()
  private var dropped = 0L
  private var seen = 0L

  fun add(output: ByteArray, count: Int) {
    kept.write(output, 0, count)
    if (kept.size >= 2 * most) trim()
  }

  fun allIsSeen() {
    seen = dropped + kept.size
  }

  fun replay() = Replay(
    output = kept.peek().readByteArray(),
    seen = (seen - dropped).coerceAtLeast(0).toInt(),
    isComplete = dropped == 0L,
    modes = before.toString(),
    skipped = (dropped - seen).coerceAtLeast(0),
  )

  private fun trim() {
    val surplus = kept.size - most
    val starts = listOf(kept.indexOf(ESCAPE, surplus), kept.indexOf(NEWLINE, surplus)).filter { it >= 0 }
    val cut = starts.minOrNull() ?: endOfASequence(surplus) ?: surplus
    before.follow(kept.readString(cut, Charsets.ISO_8859_1))
    dropped += cut
  }

  private fun endOfASequence(from: Long): Long? = kept.indexOfElement(letters, from).takeIf { it >= 0 }?.plus(1)
}
