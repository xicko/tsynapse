package expo.modules.tsynapsenative.explorer

import android.webkit.MimeTypeMap
import java.time.Instant

internal enum class EntryKind(val word: String) {
  FOLDER("folder"),
  FILE("file"),
  LINK("link"),
  OTHER("other"),
}

internal enum class LinkEnd(val word: String) {
  FOLDER("folder"),
  FILE("file"),
  NOTHING("nothing"),
}

internal fun typeByEnding(name: String): String? =
  MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substringAfterLast('.', "").lowercase())

internal data class Entry(
  val name: String,
  val kind: EntryKind,
  val leadsTo: LinkEnd? = null,
  val sizeBytes: Long? = null,
  val changedAt: Long? = null,
  val hasThumbnail: Boolean = false,
  val isArchive: Boolean = false,
) {
  val isFolder: Boolean
    get() = kind == EntryKind.FOLDER || leadsTo == LinkEnd.FOLDER

  fun toMap(): Map<String, Any> = buildMap {
    put("name", nameToShow(name))
    put("kind", kind.word)
    leadsTo?.let { put("leadsTo", it.word) }
    sizeBytes?.let { put("sizeBytes", it) }
    changedAt?.let { put("changedAt", Instant.ofEpochMilli(it).toString()) }
    if (name.startsWith('.')) put("isHidden", true)
    if (hasThumbnail) put("hasThumbnail", true)
    if (isArchive) put("isArchive", true)
  }
}

internal data class OfArchive(val path: String, val notShown: NotShown?)

internal data class Folder(
  val items: List<Entry>,
  val total: Int,
  val nextCursor: String?,
  val canWrite: Boolean,
  val archive: OfArchive? = null,
) {
  fun toMap(): Map<String, Any> = buildMap {
    put("items", items.map(Entry::toMap))
    put("total", total)
    nextCursor?.let { put("nextCursor", it) }
    put("canWrite", canWrite)
    archive?.let { put("archive", it.path) }
    archive?.notShown?.let { put("notShown", it.toMap()) }
  }
}

internal data class Details(val entry: Entry, val folder: String, val target: String?, val canWrite: Boolean) {
  fun toMap(): Map<String, Any> = entry.toMap() + buildMap {
    put("folder", folder)
    target?.let { put("target", it) }
    put("canWrite", canWrite)
    if (!canWrite) put("isReadOnly", true)
  }
}
