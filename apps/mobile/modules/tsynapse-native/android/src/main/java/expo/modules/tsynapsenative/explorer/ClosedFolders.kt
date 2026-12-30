package expo.modules.tsynapsenative.explorer

import java.io.IOException
import java.nio.file.Path
import java.nio.file.Paths

internal class ClosedFolders(folders: List<Path>) {
  private val real = folders.map { plain(realPathOf(it)) }

  fun holds(item: Path): Boolean = plain(realPathOf(item)).let { place -> real.any(place::startsWith) }

  fun isInside(item: Path): Boolean = plain(realPathOf(item)).let { place -> real.any { it.startsWith(place) } }

  fun namesIn(folder: Path): Set<String> {
    val place = plain(realPathOf(folder))
    return real.filter { it.parent == place }.map { "${it.fileName}" }.toSet()
  }

  private fun plain(place: Path): Path = Paths.get(place.toString().lowercase())

  private fun realPathOf(item: Path): Path = try {
    item.toRealPath()
  } catch (_: IOException) {
    val parent = item.parent
    if (parent == null) item else realPathOf(parent).resolve(item.fileName)
  }
}
