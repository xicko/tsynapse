package expo.modules.tsynapsenative.explorer

import expo.modules.tsynapsenative.storage.fingerprint
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.nio.file.Files
import java.nio.file.LinkOption.NOFOLLOW_LINKS
import java.nio.file.NoSuchFileException
import java.nio.file.Path
import java.util.zip.ZipFile
import kotlin.time.Duration.Companion.hours
import kotlin.time.Duration.Companion.minutes

private const val ENDING = ".zip"
private const val LARGEST_LOOK = 256L shl 20
private const val MOST_KEPT = 512L shl 20
private const val LONGEST_ENDING = 10
private val listKeptFor = 2.minutes
private val looksKeptFor = 1.hours.inWholeMilliseconds

internal fun isArchive(name: String): Boolean = name.endsWith(ENDING, ignoreCase = true)

internal fun withoutEnding(name: String): String = name.dropLast(ENDING.length).ifEmpty { name }

internal class PackedItem(val archive: Archive, val entry: Packed, val path: Path)

internal class Archives(private val scope: CoroutineScope, private val looks: File) {
  private val turn = Mutex()
  private val turnToShow = Mutex()
  private var last: Archive? = null

  fun fileOf(item: Path): Path? {
    val nearest = generateSequence(item, Path::getParent).firstOrNull { Files.exists(it, NOFOLLOW_LINKS) } ?: return null
    return nearest.takeIf { isArchive("${it.fileName}") && Files.isRegularFile(it, NOFOLLOW_LINKS) }
  }

  fun isInside(item: Path): Boolean = fileOf(item).let { it != null && it != item }

  suspend fun inside(item: Path): PackedItem? = if (isInside(item)) find(item) else null

  suspend fun find(item: Path): PackedItem? {
    val file = fileOf(item) ?: return null
    val names = if (file == item) emptyList() else file.relativize(item).map(Path::toString)
    val archive = listOf(file)
    return PackedItem(archive, archive.find(names) ?: throw NoSuchFileException("$item"), item)
  }

  private suspend fun listOf(file: Path): Archive = turn.withLock {
    last?.takeIf { it.isStill(file) }?.let { return@withLock it }
    last = null
    Archive(file).read().also { read ->
      last = read
      scope.launch {
        delay(listKeptFor)
        turn.withLock { if (last === read) last = null }
      }
    }
  }

  suspend fun picture(item: PackedItem): ByteArray {
    val bytes = ByteArrayOutputStream(item.entry.size.toInt())
    item.archive.open().use { zip -> item.entry.read(zip) { piece, count -> bytes.write(piece, 0, count) } }
    return bytes.toByteArray()
  }

  suspend fun show(item: PackedItem): Path = turnToShow.withLock {
    val size = item.entry.size
    if (size > LARGEST_LOOK) throw ExplorerException(Trouble.TOO_LARGE, "It is too large to show from the archive.")
    val ending = item.path.fileName.toString().substringAfterLast('.', "").filter(Char::isLetterOrDigit).take(LONGEST_ENDING)
    val file = File(looks, "${fingerprint(item.archive.mark, item.path)}.$ending")
    if (file.length() != size || !file.setLastModified(System.currentTimeMillis())) unpack(item, file)
    file.toPath()
  }

  private suspend fun unpack(item: PackedItem, file: File) {
    makeRoom(item.entry.size)
    val part = File(looks, nameOfPart())
    try {
      part.outputStream().use { to ->
        item.archive.open().use { zip -> item.entry.read(zip) { piece, count -> to.write(piece, 0, count) } }
      }
      if (!part.renameTo(file)) throw IOException("the unpacked file got no name")
    } finally {
      part.delete()
    }
  }

  private fun makeRoom(size: Long) {
    if (!looks.isDirectory && !looks.mkdirs()) throw IOException("there is no folder for unpacked files")
    val newest = looks.listFiles().orEmpty().sortedByDescending(File::lastModified)
    var sum = size
    for (file in newest) {
      sum += file.length()
      if (sum > MOST_KEPT || System.currentTimeMillis() - file.lastModified() > looksKeptFor) file.delete()
    }
  }
}

internal class OpenArchive : AutoCloseable {
  private var file: Path? = null
  private var zip: ZipFile? = null

  fun of(archive: Archive): ZipFile {
    zip?.takeIf { file == archive.file }?.let { return it }
    close()
    return archive.open().also {
      file = archive.file
      zip = it
    }
  }

  override fun close() {
    zip?.close()
    zip = null
  }
}
