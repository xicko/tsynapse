package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.nio.file.Path
import java.util.UUID
import kotlin.time.Duration.Companion.minutes

private const val MOST_KEPT = 8
private val keptFor = 2.minutes

internal class KeptFolders(private val scope: CoroutineScope) {
  private class Kept(val place: Path, val entries: List<Entry>, val canWrite: Boolean, val archive: OfArchive?)

  private val folders = LinkedHashMap<String, Kept>()

  fun firstPage(place: Path, entries: List<Entry>, canWrite: Boolean, limit: Int, archive: OfArchive? = null): Folder {
    val folder = Kept(place, entries, canWrite, archive)
    return page(folder, 0, limit) { keep(folder) }
  }

  fun nextPage(place: Path, cursor: String, limit: Int): Folder {
    val id = cursor.substringBefore(':')
    val from = cursor.substringAfter(':', "").toIntOrNull()
    val folder = synchronized(folders) { folders[id] }
    if (folder == null || folder.place != place || from == null || from !in folder.entries.indices) {
      throw ExplorerException(Trouble.STALE, "The list is too old.")
    }
    return page(folder, from, limit) { id }
  }

  private fun page(folder: Kept, from: Int, limit: Int, id: () -> String): Folder {
    val end = minOf(from + limit, folder.entries.size)
    val next = if (end < folder.entries.size) "${id()}:$end" else null
    return Folder(folder.entries.subList(from, end), folder.entries.size, next, folder.canWrite, folder.archive)
  }

  private fun keep(folder: Kept): String {
    val id = UUID.randomUUID().toString()
    synchronized(folders) {
      folders[id] = folder
      if (folders.size > MOST_KEPT) folders.remove(folders.keys.first())
    }
    scope.launch {
      delay(keptFor)
      synchronized(folders) { folders.remove(id) }
    }
    return id
  }
}
