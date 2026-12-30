package expo.modules.tsynapsenative.explorer

import java.io.File
import java.io.IOException
import java.nio.file.Files
import java.nio.file.Path
import java.nio.file.Paths
import java.util.UUID

private const val START = ".tsynapse-"
private const val END = ".part"

internal fun nameOfPart(): String = START + UUID.randomUUID() + END

internal class PartNotes(private val notes: File) {
  fun begin(part: Path) {
    if (!notes.isDirectory && !notes.mkdirs()) throw IOException("there is no folder for notes")
    noteOf(part).writeText(part.toString())
  }

  fun end(part: Path) {
    noteOf(part).delete()
  }

  fun removeLeftParts() {
    for (note in notes.listFiles().orEmpty()) {
      val part = Paths.get(note.readText())
      val name = part.fileName?.toString().orEmpty()
      if (name != note.name || !name.startsWith(START) || !name.endsWith(END)) {
        note.delete()
      } else if (Files.isDirectory(part.parent)) {
        Files.deleteIfExists(part)
        note.delete()
      }
    }
  }

  private fun noteOf(part: Path) = File(notes, part.fileName.toString())
}
