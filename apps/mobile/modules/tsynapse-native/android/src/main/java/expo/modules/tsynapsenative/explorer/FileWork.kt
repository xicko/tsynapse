package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import java.io.IOException
import java.nio.ByteBuffer
import java.nio.channels.FileChannel
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.DirectoryIteratorException
import java.nio.file.DirectoryNotEmptyException
import java.nio.file.Files
import java.nio.file.LinkOption.NOFOLLOW_LINKS
import java.nio.file.Path
import java.nio.file.StandardCopyOption.ATOMIC_MOVE
import java.nio.file.StandardOpenOption.CREATE_NEW
import java.nio.file.StandardOpenOption.READ
import java.nio.file.StandardOpenOption.WRITE
import java.nio.file.attribute.BasicFileAttributes
import java.nio.file.attribute.FileTime
import java.util.zip.ZipFile

private const val PIECE = 1L shl 20

internal enum class WhenThere(val word: String) {
  SKIP("skip"),
  REPLACE("replace"),
  BOTH("both"),
  ;

  companion object {
    fun of(word: String): WhenThere? = entries.find { it.word == word }
  }
}

internal enum class Deed { COPY, MOVE }

internal interface WorkWatcher {
  suspend fun choose(item: Path, there: Path): WhenThere

  fun began(item: Path)

  fun copied(bytes: Long)

  fun finished(item: Path)

  fun failed(item: Path, failure: ExplorerException)
}

internal fun renameInPlace(item: Path, target: Path) {
  Files.move(item, target, ATOMIC_MOVE)
}

internal class FileWork(
  private val watcher: WorkWatcher,
  private val trashOf: (Path) -> Trash?,
  private val closed: ClosedFolders = ClosedFolders(emptyList()),
  private val parts: PartNotes? = null,
  private val rename: (Path, Path) -> Unit = ::renameInPlace,
) {
  private val done = mutableListOf<Step>()
  val steps: List<Step>
    get() = done

  suspend fun bring(item: Path, folder: Path, deed: Deed) = guarded(item) {
    if (Files.isDirectory(item, NOFOLLOW_LINKS) && folder.toRealPath().startsWith(item.toRealPath())) {
      throw ExplorerException(Trouble.UNSUPPORTED, "A folder cannot go into itself.")
    }
    withItsNote(item) { place(item, folder.resolve(item.fileName), deed) }
  }

  suspend fun putBack(item: Path) = guarded(item) {
    factsOf(item)
    val origin = trashOf(item)?.originOf(item) ?: throw noOrigin()
    val trash = trashOf(origin) ?: throw ExplorerException(Trouble.GONE, "The place is not there any more.")
    if (trash.holds(origin)) throw noOrigin()
    if (closed.holds(origin)) throw ExplorerException(Trouble.DENIED, "The data of this app is closed.")
    withItsNote(item) {
      makeFolders(origin.parent)
      place(item, origin, Deed.MOVE)
    }
  }

  suspend fun takeOut(item: Path, folder: Path, open: OpenArchive, find: suspend () -> PackedItem) = guarded(item) {
    val packed = find()
    placePacked(packed, open.of(packed.archive), folder.resolve(packed.entry.name))
  }

  suspend fun unpack(file: Path, folder: Path, read: suspend () -> Archive) = guarded(file) {
    val archive = read()
    val target = freeNameBeside(folder.resolve(withoutEnding("${file.fileName}")), isFolder = true)
    archive.open().use { zip ->
      makeFolder(target)
      takeInside(PackedItem(archive, archive.root, file), zip, target)
    }
    archive.leftOut.forEach { watcher.failed(file.resolveSibling(it.name), it.why.refusal()) }
  }

  suspend fun trash(item: Path) = guarded(item) {
    watcher.began(item)
    putInTrash(item)
    watcher.finished(item)
  }

  suspend fun delete(item: Path) {
    if (trashOf(item)?.files?.startsWith(item) == true) {
      watcher.failed(item, ExplorerException(Trouble.UNSUPPORTED, "A whole place cannot be deleted."))
      return
    }
    if (remove(item)) trashOf(item)?.forget(item)
  }

  suspend fun takeBack(steps: List<Step>) = steps.asReversed().forEach { step ->
    when (step) {
      is Step.Moved -> guarded(step.to) { moveBack(step) }
      is Step.Copied -> guarded(step.file) { removeCopy(step) }
      is Step.MadeFolder -> guarded(step.folder) { removeEmpty(step.folder) }
      is Step.RemovedFolder -> guarded(step.folder) { makeFolder(step.folder) }
      is Step.ForgotNote -> guarded(step.place) { if (isThere(step.place)) trashOf(step.place)?.remember(step.place, step.note) }
    }
  }

  private suspend fun guarded(item: Path, work: suspend () -> Unit) {
    currentCoroutineContext().ensureActive()
    try {
      work()
    } catch (failure: IOException) {
      val refusal = explained(failure)
      watcher.failed(item, refusal)
      if (refusal.trouble == Trouble.FULL) throw refusal
    }
  }

  private suspend fun withItsNote(item: Path, work: suspend () -> Unit) {
    val before = done.size
    val trash = trashOf(item)
    val note = trash?.noteOf(item)
    work()
    if (isThere(item)) return
    trash?.forget(item)
    if (note != null) done.add(before, Step.ForgotNote(item, note))
  }

  private suspend fun place(item: Path, target: Path, deed: Deed) {
    val facts = factsOf(item)
    refuseClosed(item, facts)
    if (Files.exists(target, NOFOLLOW_LINKS) && Files.isSameFile(item, target)) {
      if (deed == Deed.COPY) carry(item, facts, freeNameBeside(target, facts.isDirectory), deed)
      return
    }
    settle(item, facts.isDirectory, target, { bringInside(item, target, deed) }) { carry(item, facts, it, deed) }
  }

  private suspend fun placePacked(item: PackedItem, zip: ZipFile, target: Path): Unit =
    settle(item.path, item.entry.isFolder, target, { takeInside(item, zip, target) }) { write(item, zip, it) }

  private suspend fun settle(
    item: Path,
    isFolder: Boolean,
    target: Path,
    merge: suspend () -> Unit,
    carry: suspend (Path) -> Unit,
  ) {
    if (!Files.exists(target, NOFOLLOW_LINKS)) return carry(target)
    when (watcher.choose(item, target)) {
      WhenThere.SKIP -> Unit

      WhenThere.BOTH -> carry(freeNameBeside(target, isFolder))

      WhenThere.REPLACE -> {
        val isFolderThere = Files.isDirectory(target, NOFOLLOW_LINKS)
        if (isFolder != isFolderThere) throw ExplorerException(Trouble.EXISTS, "A file and a folder have the same name.")
        if (isFolderThere) return merge()
        putInTrash(target)
        carry(target)
      }
    }
  }

  private suspend fun write(item: PackedItem, zip: ZipFile, target: Path) {
    watcher.began(item.path)
    if (item.entry.isFolder) {
      makeFolder(target)
      return takeInside(item, zip, target)
    }
    fill(target, item.entry.changedAt?.let(FileTime::fromMillis)) { part ->
      FileChannel.open(part, CREATE_NEW, WRITE).use { to ->
        item.entry.read(zip) { piece, count ->
          val rest = ByteBuffer.wrap(piece, 0, count)
          while (rest.hasRemaining()) to.write(rest)
          watcher.copied(count.toLong())
        }
      }
    }
    noteCopy(target)
    watcher.finished(item.path)
  }

  private suspend fun takeInside(item: PackedItem, zip: ZipFile, target: Path) {
    if (closed.holds(target)) throw ExplorerException(Trouble.DENIED, "The data of this app is closed.")
    for (child in item.entry.children.values) {
      val inside = PackedItem(item.archive, child, item.path.resolve(child.name))
      guarded(inside.path) { placePacked(inside, zip, target.resolve(child.name)) }
    }
  }

  private suspend fun carry(item: Path, facts: BasicFileAttributes, target: Path, deed: Deed) {
    watcher.began(item)
    when {
      deed == Deed.MOVE && !hasClosed(item, facts) && isRenamed(item, target) -> done += Step.Moved(item, target)

      facts.isDirectory -> {
        makeFolder(target)
        return bringInside(item, target, deed)
      }

      facts.isRegularFile -> carryFile(item, facts, target, deed)

      facts.isSymbolicLink -> carryLink(item, target, deed)

      else -> throw ExplorerException(Trouble.UNSUPPORTED, "It is not a file.")
    }
    watcher.finished(item)
  }

  private suspend fun bringInside(item: Path, target: Path, deed: Deed) {
    for (child in childrenOf(item)) guarded(child) { place(child, target.resolve(child.fileName), deed) }
    if (deed == Deed.MOVE) removeEmpty(item)
  }

  private suspend fun carryFile(item: Path, facts: BasicFileAttributes, target: Path, deed: Deed) {
    fill(target, facts.lastModifiedTime()) { part ->
      val copied = copyContent(item, part, isLasting = deed == Deed.MOVE)
      if (copied != Files.size(item)) throw ExplorerException(Trouble.STALE, "The file changed while it was copied.")
    }
    if (deed == Deed.MOVE) {
      Files.delete(item)
      done += Step.Moved(item, target)
    } else {
      noteCopy(target)
    }
  }

  private suspend fun fill(target: Path, changedAt: FileTime?, write: suspend (Path) -> Unit) {
    val part = target.resolveSibling(nameOfPart())
    parts?.begin(part)
    try {
      write(part)
      changedAt?.let { keepTime(part, it) }
      Files.move(part, target)
    } finally {
      Files.deleteIfExists(part)
      parts?.end(part)
    }
  }

  private fun noteCopy(target: Path) {
    val now = factsOf(target)
    done += Step.Copied(target, now.size(), now.lastModifiedTime().toMillis())
  }

  private suspend fun copyContent(item: Path, part: Path, isLasting: Boolean): Long = FileChannel.open(item, READ).use { from ->
    FileChannel.open(part, CREATE_NEW, WRITE).use { to ->
      var position = 0L
      while (true) {
        currentCoroutineContext().ensureActive()
        val moved = from.transferTo(position, PIECE, to)
        if (moved <= 0) break
        position += moved
        watcher.copied(moved)
      }
      if (isLasting) to.force(true)
      position
    }
  }

  private fun keepTime(part: Path, changedAt: FileTime) {
    try {
      Files.setLastModifiedTime(part, changedAt)
    } catch (_: IOException) {
      return
    }
  }

  private fun carryLink(item: Path, target: Path, deed: Deed) {
    Files.createSymbolicLink(target, Files.readSymbolicLink(item))
    if (deed == Deed.MOVE) {
      Files.delete(item)
      done += Step.Moved(item, target)
    } else {
      noteCopy(target)
    }
  }

  private fun isRenamed(item: Path, target: Path): Boolean = try {
    rename(item, target)
    true
  } catch (_: AtomicMoveNotSupportedException) {
    false
  }

  private fun putInTrash(item: Path) {
    val trash = trashOf(item) ?: throw ExplorerException(Trouble.UNSUPPORTED, "There is no trash here.")
    if (trash.holds(item)) throw ExplorerException(Trouble.UNSUPPORTED, "It cannot go to the trash.")
    if (hasClosed(item, factsOf(item))) throw ExplorerException(Trouble.DENIED, "The data of this app is in there.")
    val place = trash.reserve(item)
    var isThere = false
    try {
      rename(item, place)
      isThere = true
    } finally {
      if (!isThere) trash.forget(place)
    }
    done += Step.Moved(item, place)
  }

  private suspend fun moveBack(step: Step.Moved) {
    val facts = factsOf(step.to)
    if (Files.exists(step.from, NOFOLLOW_LINKS)) throw ExplorerException(Trouble.EXISTS, "The name is taken.")
    carry(step.to, facts, step.from, Deed.MOVE)
    trashOf(step.to)?.forget(step.to)
  }

  private fun removeCopy(step: Step.Copied) {
    val facts = factsOf(step.file)
    if (facts.size() != step.size || facts.lastModifiedTime().toMillis() != step.changedAt) {
      throw ExplorerException(Trouble.STALE, "The file changed since.")
    }
    putInTrash(step.file)
  }

  private suspend fun remove(item: Path): Boolean {
    var isGone = false
    guarded(item) {
      watcher.began(item)
      val facts = factsOf(item)
      refuseClosed(item, facts)
      val isEmpty = !facts.isDirectory || childrenOf(item).map { remove(it) }.all { it }
      if (isEmpty) Files.delete(item)
      isGone = isEmpty
      if (isGone) watcher.finished(item)
    }
    return isGone
  }

  private fun hasClosed(item: Path, facts: BasicFileAttributes) = facts.isDirectory && closed.isInside(item)

  private fun refuseClosed(item: Path, facts: BasicFileAttributes) {
    if (facts.isDirectory && closed.holds(item)) throw ExplorerException(Trouble.DENIED, "The data of this app is closed.")
  }

  private fun makeFolders(folder: Path) {
    if (Files.isDirectory(folder)) return
    folder.parent?.let(::makeFolders)
    makeFolder(folder)
  }

  private fun makeFolder(folder: Path) {
    Files.createDirectory(folder)
    done += Step.MadeFolder(folder)
  }

  private fun removeEmpty(folder: Path) {
    try {
      Files.delete(folder)
      done += Step.RemovedFolder(folder)
    } catch (_: DirectoryNotEmptyException) {
      return
    }
  }

  private fun childrenOf(folder: Path): List<Path> = try {
    Files.newDirectoryStream(folder).use { it.toList() }
  } catch (failure: DirectoryIteratorException) {
    throw failure.cause ?: IOException(failure)
  }

  private fun isThere(item: Path) = Files.exists(item, NOFOLLOW_LINKS)

  private fun noOrigin() = ExplorerException(Trouble.NO_ORIGIN, "Nobody noted where it was.")

  private fun factsOf(item: Path) = Files.readAttributes(item, BasicFileAttributes::class.java, NOFOLLOW_LINKS)
}
