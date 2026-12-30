package expo.modules.tsynapsenative.explorer

import java.nio.file.Path

internal enum class PlaceKind(val word: String) {
  STORAGE("storage"),
  DOCUMENTS("documents"),
  DOWNLOADS("downloads"),
  PICTURES("pictures"),
  MUSIC("music"),
  VIDEOS("videos"),
  CARD("card"),
  DISK("disk"),
  TRASH("trash"),
}

internal enum class PlaceState(val word: String) {
  READY("ready"),
  NEEDS_RIGHT("needs_right"),
}

internal data class Place(
  val id: String,
  val kind: PlaceKind,
  val root: Path,
  val name: String? = null,
  val state: PlaceState = PlaceState.READY,
  val freeBytes: Long? = null,
  val totalBytes: Long? = null,
) {
  val isVolume: Boolean
    get() = kind == PlaceKind.STORAGE || kind == PlaceKind.CARD || kind == PlaceKind.DISK

  private val can: List<String>
    get() = when {
      state != PlaceState.READY -> emptyList()
      kind == PlaceKind.TRASH -> listOf("write", "thumbnails")
      else -> listOf("write", "trash", "thumbnails")
    }

  fun toMap(): Map<String, Any> = buildMap {
    put("id", id)
    put("kind", kind.word)
    name?.let { put("name", it) }
    put("state", state.word)
    put("can", can)
    freeBytes?.let { put("freeBytes", it) }
    totalBytes?.let { put("totalBytes", it) }
  }
}

internal fun interface Places {
  fun all(): List<Place>

  fun closed(): List<Path> = emptyList()
}

internal fun List<Place>.volumeOf(item: Path): Path? =
  filter { it.isVolume && item.startsWith(it.root) }.map(Place::root).maxByOrNull(Path::getNameCount)

internal fun List<Place>.trashOf(item: Path): Trash? = volumeOf(item)?.let { Trash(it) }
