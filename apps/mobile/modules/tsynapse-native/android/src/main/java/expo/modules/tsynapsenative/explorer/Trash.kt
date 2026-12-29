package expo.modules.tsynapsenative.explorer

import android.net.Uri
import java.nio.file.FileAlreadyExistsException
import java.nio.file.Files
import java.nio.file.LinkOption.NOFOLLOW_LINKS
import java.nio.file.Path
import java.nio.file.StandardOpenOption.CREATE_NEW
import java.nio.file.StandardOpenOption.WRITE
import java.time.LocalDateTime
import java.time.temporal.ChronoUnit

private const val NOTE = ".trashinfo"

internal class Trash(private val volume: Path, private val now: () -> LocalDateTime = LocalDateTime::now) {
  val files: Path = volume.resolve(".Trash/files")
  private val notes = volume.resolve(".Trash/info")

  fun holds(item: Path): Boolean = item.startsWith(files.parent) || files.startsWith(item)

  fun reserve(item: Path): Path {
    Files.createDirectories(files)
    Files.createDirectories(notes)
    val origin = Uri.encode(volume.relativize(item).toString(), "/")
    val note = "[Trash Info]\nPath=$origin\nDeletionDate=${now().truncatedTo(ChronoUnit.SECONDS)}\n"
    for (place in namesBeside(files.resolve(item.fileName), Files.isDirectory(item, NOFOLLOW_LINKS))) {
      if (Files.exists(place, NOFOLLOW_LINKS)) continue
      try {
        Files.write(noteOf(place), note.toByteArray(), CREATE_NEW, WRITE)
        return place
      } catch (_: FileAlreadyExistsException) {
        continue
      }
    }
    throw ExplorerException(Trouble.EXISTS, "The name is taken.")
  }

  fun forget(place: Path) {
    if (place.parent == files) Files.deleteIfExists(noteOf(place))
  }

  private fun noteOf(place: Path) = notes.resolve("${place.fileName}$NOTE")
}
