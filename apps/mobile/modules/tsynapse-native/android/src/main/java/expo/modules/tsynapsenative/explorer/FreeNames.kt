package expo.modules.tsynapsenative.explorer

import java.nio.file.Files
import java.nio.file.LinkOption.NOFOLLOW_LINKS
import java.nio.file.Path

internal fun namesBeside(wanted: Path, isFolder: Boolean): Sequence<Path> {
  val name = wanted.fileName.toString()
  val dot = if (isFolder) -1 else name.lastIndexOf('.')
  val stem = if (dot > 0) name.take(dot) else name
  val ending = name.removePrefix(stem)
  return sequenceOf(wanted) + generateSequence(2) { it + 1 }.map { wanted.resolveSibling("$stem ($it)$ending") }
}

internal fun freeNameBeside(wanted: Path, isFolder: Boolean): Path =
  namesBeside(wanted, isFolder).first { !Files.exists(it, NOFOLLOW_LINKS) }
