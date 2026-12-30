package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import java.io.EOFException
import java.nio.channels.FileChannel
import java.nio.file.Files
import java.nio.file.Path
import java.nio.file.StandardOpenOption.READ
import java.util.zip.CRC32
import java.util.zip.ZipEntry
import java.util.zip.ZipException
import java.util.zip.ZipFile

internal const val DEEPEST = 200
private const val LONGEST_NAME = 4096
private const val PIECE = 64 shl 10
private const val SURELY_SMALL = 1L shl 30
private const val MOST_GROWTH = 200
private const val FIRST_MOMENT = 315_619_200_000L
private const val LARGEST_PICTURE = 16L shl 20

internal class Packed(val name: String, val isFolder: Boolean, val zipName: String = "") {
  val children = LinkedHashMap<String, Packed>()
  var changedAt: Long? = null
    private set
  var size = 0L
    private set
  private var check = -1L
  private var isLink = false
  private var isFarTooLarge = false

  fun knowing(entry: ZipEntry, links: Set<String>) = apply {
    changedAt = entry.time.takeIf { it >= FIRST_MOMENT }
    if (isFolder) return@apply
    size = maxOf(entry.size, 0)
    check = entry.crc
    isLink = entry.name in links
    isFarTooLarge = size > SURELY_SMALL && size / maxOf(entry.compressedSize, 1) > MOST_GROWTH
  }

  fun toEntry(typeOf: (String) -> String?): Entry = when {
    isFolder -> Entry(name, EntryKind.FOLDER, changedAt = changedAt)

    isLink -> Entry(name, EntryKind.LINK, leadsTo = LinkEnd.NOTHING, changedAt = changedAt)

    else -> {
      val isPicture = size in 1..LARGEST_PICTURE && typeOf(name)?.startsWith("image/") == true
      Entry(name, EntryKind.FILE, sizeBytes = size, changedAt = changedAt, hasThumbnail = isPicture)
    }
  }

  fun files(): Sequence<Packed> = if (isFolder) children.values.asSequence().flatMap(Packed::files) else sequenceOf(this)

  suspend fun read(zip: ZipFile, take: suspend (ByteArray, Int) -> Unit) {
    if (isLink) throw ExplorerException(Trouble.UNSUPPORTED, "A link in an archive can lead anywhere.")
    if (isFarTooLarge) throw ExplorerException(Trouble.TOO_LARGE, "It would become far too large.")
    val found = CRC32()
    var length = 0L
    val piece = ByteArray(PIECE)
    try {
      val content = zip.getInputStream(zip.getEntry(zipName) ?: throw damaged())
      content.use {
        while (true) {
          currentCoroutineContext().ensureActive()
          val count = content.read(piece)
          if (count < 0) break
          length += count
          if (length > size) throw damaged()
          found.update(piece, 0, count)
          take(piece, count)
        }
      }
    } catch (failure: ZipException) {
      throw damaged(failure)
    } catch (failure: EOFException) {
      throw damaged(failure)
    }
    if (length != size || (check >= 0 && check != found.value)) throw damaged()
  }
}

internal enum class WhyNotShown(val word: String, val refusal: () -> ExplorerException) {
  TWICE("twice", ::twice),
  TOO_LONG("too_long", ::tooDeep),
}

internal class LeftOut(val name: String, val why: WhyNotShown)

internal data class NotShown(val count: Int, val why: String) {
  fun toMap(): Map<String, Any> = mapOf("count" to count, "why" to why)
}

private fun twice() = ExplorerException(Trouble.EXISTS, "This name is in the archive twice.")

private fun tooDeep() = ExplorerException(Trouble.BAD_NAME, "The path is too long.")

internal class Archive(val file: Path) {
  val root = Packed("", isFolder = true)
  val leftOut = mutableListOf<LeftOut>()
  private val size = Files.size(file)
  private val changedAt = Files.getLastModifiedTime(file)
  private var letters = Charsets.UTF_8
  private var count = 0

  val mark = "$file|$size|${changedAt.toMillis()}"

  fun isStill(other: Path) = other == file && Files.size(file) == size && Files.getLastModifiedTime(file) == changedAt

  fun find(names: List<String>): Packed? = names.fold<String, Packed?>(root) { above, name -> above?.children?.get(name) }

  fun notShown(): NotShown? {
    val why = leftOut.map(LeftOut::why).distinct()
    return if (why.isEmpty()) null else NotShown(leftOut.size, why.singleOrNull()?.word ?: "several")
  }

  fun open(): ZipFile = try {
    ZipFile(file.toFile(), letters)
  } catch (failure: ZipException) {
    throw damaged(failure)
  }

  suspend fun read(): Archive {
    val list = FileChannel.open(file, READ).use(::listOfZip)
    letters = list.letters
    open().use { zip ->
      var left = size
      for (entry in zip.entries()) {
        currentCoroutineContext().ensureActive()
        left -= maxOf(entry.compressedSize, 0)
        if (left < 0) throw damaged()
        put(entry, list.links)
      }
    }
    if (root.children.isEmpty() && leftOut.isNotEmpty()) throw ExplorerException(Trouble.DAMAGED, "No name in this archive can be used.")
    return this
  }

  private fun put(entry: ZipEntry, links: Set<String>) {
    val names = partsOf(entry.name)
    if (names.isEmpty()) return
    if (names.size > DEEPEST || entry.name.length > LONGEST_NAME) {
      leftOut += LeftOut(names.last(), WhyNotShown.TOO_LONG)
      return
    }
    val above = names.dropLast(1).fold<String, Packed?>(root, ::folderIn)
    val known = above?.children?.get(names.last())
    when {
      above != null && known == null -> add(above, Packed(names.last(), entry.isDirectory, entry.name)).knowing(entry, links)
      known != null && known.isFolder && entry.isDirectory -> known.knowing(entry, links)
      else -> leftOut += LeftOut(names.last(), WhyNotShown.TWICE)
    }
  }

  private fun folderIn(above: Packed?, name: String): Packed? {
    if (above == null) return null
    val known = above.children[name] ?: return add(above, Packed(name, isFolder = true))
    return known.takeIf(Packed::isFolder)
  }

  private fun add(above: Packed, one: Packed): Packed {
    if (++count > MOST_PACKED) throw tooMany()
    above.children[one.name] = one
    return one
  }
}
