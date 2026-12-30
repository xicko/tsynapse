package expo.modules.tsynapsenative.explorer

import java.io.IOException
import java.nio.ByteBuffer
import java.nio.ByteOrder.LITTLE_ENDIAN
import java.nio.channels.FileChannel
import java.nio.charset.Charset

internal const val MOST_PACKED = 100_000
private const val LONGEST_LIST = 16L shl 20

private const val END = 0x06054b50
private const val END_SIZE = 22
private const val LONGEST_NOTE = 0xffff
private const val LARGE_END = 0x06064b50
private const val LARGE_END_SIZE = 56
private const val WAY_TO_LARGE_END = 0x07064b50
private const val WAY_SIZE = 20
private const val HEAD = 0x02014b50
private const val HEAD_SIZE = 46
private const val SHORT = 0xffff
private const val INT = 0xffffffffL
private const val IS_LOCKED = 1
private const val UNIX = 3
private const val KIND = 0xf000
private const val LINK = 0xa000

private class ListPlace(val begin: Long, val length: Long, val count: Long)

internal fun damaged(cause: IOException? = null) =
  ExplorerException(Trouble.DAMAGED, "This archive is damaged, or it is another kind of file.", cause)

internal fun tooMany() = ExplorerException(Trouble.UNSUPPORTED, "This archive holds too much for this phone.")

internal class ZipList(val links: Set<String>, val letters: Charset)

internal fun listOfZip(file: FileChannel): ZipList {
  val place = placeOfList(file)
  if (place.count > MOST_PACKED || place.length > LONGEST_LIST) throw tooMany()
  if (place.begin < 0) throw damaged()
  val list = file.part(place.begin, place.length.toInt())
  val links = mutableSetOf<String>()
  var letters = Charsets.UTF_8
  var count = 0
  while (list.remaining() >= HEAD_SIZE) {
    val at = list.position()
    if (list.getInt(at) != HEAD) throw damaged()
    if (++count > MOST_PACKED) throw tooMany()
    if (list.getShort(at + 8).toInt() and IS_LOCKED != 0) {
      throw ExplorerException(Trouble.LOCKED, "This archive is locked with a password.")
    }
    val lengths = listOf(28, 30, 32).map { list.short(at + it) }
    val next = at + HEAD_SIZE + lengths.sum()
    if (next > list.limit()) throw damaged()
    val name = String(list.array(), at + HEAD_SIZE, lengths.first(), Charsets.UTF_8)
    if (leadsOut(name)) throw ExplorerException(Trouble.UNSUPPORTED, "Names in this archive lead out of it.")
    if ('\uFFFD' in name) letters = Charsets.ISO_8859_1
    if (list.get(at + 5).toInt() == UNIX && list.short(at + 40) and KIND == LINK) links += name
    list.position(next)
  }
  return ZipList(links, letters)
}

internal fun partsOf(name: String): List<String> {
  val plain = generateSequence(name) { if (it.startsWith("./")) it.drop(2) else null }.last().removeSuffix("/")
  return if (plain.isEmpty() || plain == ".") emptyList() else plain.split('/')
}

private fun leadsOut(name: String): Boolean =
  '\u0000' in name || partsOf(name).any { it.isEmpty() || it == "." || it == ".." }

private fun placeOfList(file: FileChannel): ListPlace {
  val size = file.size()
  val tail = file.part(maxOf(size - END_SIZE - LONGEST_NOTE, 0), minOf(size, (END_SIZE + LONGEST_NOTE).toLong()).toInt())
  val at = (tail.limit() - END_SIZE downTo 0).firstOrNull { tail.getInt(it) == END } ?: throw damaged()
  if (at + END_SIZE + tail.short(at + 20) != tail.limit()) throw damaged()
  val end = size - tail.limit() + at
  val length = tail.int(at + 12)
  val count = tail.short(at + 10).toLong()
  if (length == INT || tail.int(at + 16) == INT || count == SHORT.toLong()) placeInLarge(file, end)?.let { return it }
  return ListPlace(end - length, length, count)
}

private fun placeInLarge(file: FileChannel, end: Long): ListPlace? {
  if (end < WAY_SIZE) return null
  val way = file.part(end - WAY_SIZE, WAY_SIZE)
  if (way.getInt(0) != WAY_TO_LARGE_END) return null
  val at = way.getLong(8)
  if (at !in 0..end - WAY_SIZE - LARGE_END_SIZE) throw damaged()
  val large = file.part(at, LARGE_END_SIZE)
  if (large.getInt(0) != LARGE_END) return null
  val (count, length) = large.getLong(32) to large.getLong(40)
  if (length !in 0..at || count < 0) throw damaged()
  return ListPlace(at - length, length, count)
}

private fun FileChannel.part(begin: Long, length: Int): ByteBuffer {
  val part = ByteBuffer.allocate(length).order(LITTLE_ENDIAN)
  while (part.hasRemaining()) if (read(part, begin + part.position()) < 0) throw damaged()
  part.flip()
  return part
}

private fun ByteBuffer.short(at: Int): Int = getShort(at).toInt() and SHORT

private fun ByteBuffer.int(at: Int): Long = getInt(at).toLong() and INT
