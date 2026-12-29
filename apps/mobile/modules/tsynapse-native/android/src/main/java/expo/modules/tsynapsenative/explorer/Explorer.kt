package expo.modules.tsynapsenative.explorer

import android.icu.text.CollationKey
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.withContext
import java.io.IOException
import java.nio.file.DirectoryIteratorException
import java.nio.file.Files
import java.nio.file.LinkOption.NOFOLLOW_LINKS
import java.nio.file.NoSuchFileException
import java.nio.file.Path
import java.nio.file.attribute.BasicFileAttributes

private const val MOST_ENTRIES = 200_000
private const val LARGEST_PAGE = 1_000

internal data class FolderWish(
  val placeId: String,
  val path: String,
  val sort: SortBy = SortBy.NAME,
  val isDescending: Boolean = false,
  val withHidden: Boolean = false,
  val search: String = "",
  val limit: Int = 200,
  val cursor: String? = null,
)

internal class Explorer(
  private val places: Places,
  private val names: () -> (String) -> CollationKey,
  private val typeOf: (String) -> String?,
  scope: CoroutineScope,
) {
  private val kept = KeptFolders(scope)

  suspend fun places(): List<Place> = reading { places.all() }

  suspend fun list(wish: FolderWish): Folder = reading {
    val limit = wish.limit.coerceIn(1, LARGEST_PAGE)
    val folder = locate(wish.placeId, wish.path)
    if (wish.cursor != null) return@reading kept.nextPage(folder, wish.cursor, limit)
    val sorted = inOrder(entriesOf(folder, choiceOf(wish)), wish.sort, wish.isDescending, names())
    kept.firstPage(folder, sorted, Files.isWritable(folder), limit)
  }

  suspend fun look(placeId: String, path: String): Details = reading {
    val item = locate(placeId, path)
    val facts = Files.readAttributes(item, BasicFileAttributes::class.java, NOFOLLOW_LINKS)
    val target = if (facts.isSymbolicLink) Files.readSymbolicLink(item).toString() else null
    Details(entryOf(item, facts), item.parent.toString(), target, Files.isWritable(item))
  }

  suspend fun find(placeId: String, path: String): Path = reading { locate(placeId, path) }

  suspend fun describe(item: Path): Entry = reading { entryNow(item) }

  suspend fun makeFolder(placeId: String, path: String, name: String): Entry = reading {
    entryNow(Files.createDirectory(locate(placeId, path).resolve(nameOnDisk(name))))
  }

  suspend fun rename(placeId: String, path: String, name: String): Entry = reading {
    val item = locate(placeId, path)
    if (path.isEmpty()) throw ExplorerException(Trouble.UNSUPPORTED, "A whole place keeps its name.")
    val target = item.resolveSibling(nameOnDisk(name))
    if (Files.exists(target, NOFOLLOW_LINKS) && !Files.isSameFile(item, target)) {
      throw ExplorerException(Trouble.EXISTS, "The name is taken.")
    }
    renameInPlace(item, target)
    entryNow(target)
  }

  private fun entryNow(item: Path) = entryOf(item, Files.readAttributes(item, BasicFileAttributes::class.java, NOFOLLOW_LINKS))

  private suspend fun <T> reading(work: suspend CoroutineScope.() -> T): T = withContext(Dispatchers.IO) {
    try {
      work()
    } catch (failure: DirectoryIteratorException) {
      throw explained(failure.cause ?: IOException(failure))
    } catch (failure: IOException) {
      throw explained(failure)
    }
  }

  private fun locate(placeId: String, path: String): Path {
    val place = places.all().find { it.id == placeId }
    if (place == null || !Files.exists(place.root)) throw ExplorerException(Trouble.GONE, "The place is not there any more.")
    if (place.state != PlaceState.READY) throw ExplorerException(Trouble.DENIED, "The app may not see all files.")
    val item = namesOnDisk(path).fold(place.root, Path::resolve)
    if (ClosedFolders(places.closed()).holds(item)) throw ExplorerException(Trouble.DENIED, "The data of this app is closed.")
    return item
  }

  private fun choiceOf(wish: FolderWish): (String) -> Boolean {
    val words = wish.search.split(' ').filter(String::isNotEmpty)
    return { name -> (wish.withHidden || !name.startsWith('.')) && words.all { name.contains(it, ignoreCase = true) } }
  }

  private suspend fun entriesOf(folder: Path, isWished: (String) -> Boolean): List<Entry> = withContext(Dispatchers.IO) {
    val closed = ClosedFolders(places.closed()).namesIn(folder)
    val entries = mutableListOf<Entry>()
    Files.newDirectoryStream(folder).use { items ->
      for (item in items) {
        ensureActive()
        val name = item.fileName.toString()
        if (!isWished(name) || name.lowercase() in closed) continue
        if (entries.size == MOST_ENTRIES) throw ExplorerException(Trouble.UNSUPPORTED, "The folder has more than $MOST_ENTRIES entries.")
        entryIfThere(item)?.let(entries::add)
      }
    }
    entries
  }

  private fun entryIfThere(item: Path): Entry? = try {
    entryOf(item, Files.readAttributes(item, BasicFileAttributes::class.java, NOFOLLOW_LINKS))
  } catch (_: NoSuchFileException) {
    null
  } catch (_: IOException) {
    Entry(item.fileName.toString(), EntryKind.OTHER)
  }

  private fun entryOf(item: Path, facts: BasicFileAttributes): Entry {
    val name = item.fileName.toString()
    val changedAt = facts.lastModifiedTime().toMillis()
    return when {
      facts.isDirectory -> Entry(name, EntryKind.FOLDER, changedAt = changedAt)
      facts.isRegularFile -> file(name, facts.size(), changedAt)
      facts.isSymbolicLink -> Entry(name, EntryKind.LINK, leadsTo = endOf(item), changedAt = changedAt)
      else -> Entry(name, EntryKind.OTHER, changedAt = changedAt)
    }
  }

  private fun file(name: String, size: Long, changedAt: Long): Entry {
    val type = typeOf(name)
    return Entry(
      name,
      EntryKind.FILE,
      sizeBytes = size,
      changedAt = changedAt,
      hasThumbnail = size > 0 && type != null && (type.startsWith("image/") || type.startsWith("video/")),
    )
  }

  private fun endOf(link: Path): LinkEnd = when {
    Files.isDirectory(link) -> LinkEnd.FOLDER
    Files.exists(link) -> LinkEnd.FILE
    else -> LinkEnd.NOTHING
  }
}
