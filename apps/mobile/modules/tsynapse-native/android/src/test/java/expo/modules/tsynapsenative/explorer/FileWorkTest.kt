package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.IOException
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.Files
import java.nio.file.LinkOption.NOFOLLOW_LINKS
import java.nio.file.Path
import java.nio.file.attribute.FileTime
import java.time.LocalDateTime

private class Watcher(var answer: WhenThere? = null) : WorkWatcher {
  val questions = mutableListOf<String>()
  val failures = mutableMapOf<String, Trouble>()
  var bytes = 0L
  var onCopied = {}

  override suspend fun choose(item: Path, there: Path): WhenThere {
    questions += there.fileName.toString()
    return answer ?: throw AssertionError("nobody expects a question")
  }

  override fun began(item: Path) = Unit

  override fun copied(bytes: Long) {
    this.bytes += bytes
    onCopied()
  }

  override fun finished(item: Path) = Unit

  override fun failed(item: Path, failure: ExplorerException) {
    failures[item.fileName.toString()] = failure.trouble
  }
}

@RunWith(RobolectricTestRunner::class)
class FileWorkTest {
  @get:Rule val disk = TemporaryFolder()

  private val watcher = Watcher()
  private lateinit var phone: Path
  private lateinit var card: Path

  @Before
  fun makeVolumes() {
    phone = disk.newFolder("phone").toPath()
    card = disk.newFolder("card").toPath()
  }

  private fun volumeOf(item: Path) = if (item.startsWith(phone)) phone else card

  private fun renameInside(item: Path, target: Path) {
    if (volumeOf(item) != volumeOf(target)) throw AtomicMoveNotSupportedException("$item", "$target", "another volume")
    renameInPlace(item, target)
  }

  private fun work(closed: List<Path> = emptyList()) = FileWork(
    watcher,
    { Trash(volumeOf(it)) { LocalDateTime.of(2026, 12, 28, 1, 2, 3) } },
    ClosedFolders(closed),
    rename = ::renameInside,
  )

  private fun Path.file(path: String, content: String = path): Path {
    val file = resolve(path)
    Files.createDirectories(file.parent)
    Files.write(file, content.toByteArray())
    return Files.setLastModifiedTime(file, FileTime.fromMillis(1_000))
  }

  private fun Path.tree(): Map<String, String> = Files.walk(this).use { items ->
    items.filter { !Files.isDirectory(it, NOFOLLOW_LINKS) }.toList().associate { "${relativize(it)}" to String(Files.readAllBytes(it)) }
  }

  private fun FileWork.takenBack() = runBlocking { work().takeBack(steps) }

  @Test
  fun `copies a folder with its times and leaves no part behind`() {
    val trip = phone.file("Trip/day/a.jpg").parent.parent
    val work = work()
    runBlocking { work.bring(trip, card, Deed.COPY) }
    assertEquals(mapOf("Trip/day/a.jpg" to "Trip/day/a.jpg"), card.tree())
    assertEquals(1_000, Files.getLastModifiedTime(card.resolve("Trip/day/a.jpg")).toMillis())
    assertEquals(mapOf("Trip/day/a.jpg" to "Trip/day/a.jpg"), phone.tree())
    work.takenBack()
    assertEquals(setOf(".Trash"), card.toFile().list()?.toSet())
  }

  @Test
  fun `moves to another volume and back`() {
    val trip = phone.file("Trip/day/a.jpg").parent.parent
    phone.file("Trip/b.jpg")
    val before = phone.tree()
    val work = work()
    runBlocking { work.bring(trip, card, Deed.MOVE) }
    assertEquals(before, card.tree())
    assertEquals(emptyList<String>(), phone.toFile().list()?.toList())
    work.takenBack()
    assertEquals(before, phone.tree())
    assertEquals(emptyList<String>(), card.toFile().list()?.toList())
  }

  @Test
  fun `moves inside of a volume without copying`() {
    val file = phone.file("a.jpg")
    val folder = Files.createDirectory(phone.resolve("Trip"))
    runBlocking { work().bring(file, folder, Deed.MOVE) }
    assertEquals(setOf("Trip/a.jpg"), phone.tree().keys)
    assertEquals(0, watcher.bytes)
  }

  @Test
  fun `asks when a name is taken and does what the owner says`() {
    val file = phone.file("a.tar.gz", "new")
    val there = card.file("a.tar.gz", "old")
    watcher.answer = WhenThere.SKIP
    runBlocking { work().bring(file, card, Deed.COPY) }
    assertEquals(mapOf("a.tar.gz" to "old"), card.tree())
    watcher.answer = WhenThere.BOTH
    runBlocking { work().bring(file, card, Deed.COPY) }
    assertEquals(mapOf("a.tar.gz" to "old", "a.tar (2).gz" to "new"), card.tree())
    watcher.answer = WhenThere.REPLACE
    val work = work()
    runBlocking { work.bring(file, card, Deed.COPY) }
    assertEquals("new", String(Files.readAllBytes(there)))
    assertEquals("old", String(Files.readAllBytes(card.resolve(".Trash/files/a.tar.gz"))))
    work.takenBack()
    assertEquals("old", String(Files.readAllBytes(there)))
    assertEquals(List(3) { "a.tar.gz" }, watcher.questions)
  }

  @Test
  fun `puts two folders of one name together`() {
    val trip = phone.file("Trip/a.jpg", "new").parent
    phone.file("Trip/b.jpg")
    card.file("Trip/a.jpg", "old")
    card.file("Trip/c.jpg")
    watcher.answer = WhenThere.REPLACE
    runBlocking { work().bring(trip, card, Deed.MOVE) }
    val inside = card.tree().filterKeys { it.startsWith("Trip/") }
    assertEquals(mapOf("Trip/a.jpg" to "new", "Trip/b.jpg" to "Trip/b.jpg", "Trip/c.jpg" to "Trip/c.jpg"), inside)
    assertEquals(listOf("Trip", "a.jpg"), watcher.questions)
    assertTrue(Files.notExists(trip))
  }

  @Test
  fun `never lets a file take the place of a folder`() {
    val file = phone.file("Trip", "a file")
    card.file("Trip/a.jpg")
    watcher.answer = WhenThere.REPLACE
    runBlocking { work().bring(file, card, Deed.MOVE) }
    assertEquals(mapOf("Trip" to Trouble.EXISTS), watcher.failures)
    assertEquals(setOf("Trip/a.jpg"), card.tree().keys)
    assertTrue(Files.exists(file))
  }

  @Test
  fun `makes a second one when it is copied to where it is`() {
    val file = phone.file("a.jpg")
    runBlocking {
      work().bring(file, phone, Deed.COPY)
      work().bring(file, phone, Deed.MOVE)
    }
    assertEquals(setOf("a.jpg", "a (2).jpg"), phone.tree().keys)
  }

  @Test
  fun `puts no folder into itself`() {
    val inside = phone.file("Trip/day/a.jpg").parent
    runBlocking { work().bring(phone.resolve("Trip"), inside, Deed.MOVE) }
    assertEquals(mapOf("Trip" to Trouble.UNSUPPORTED), watcher.failures)
    assertEquals(setOf("Trip/day/a.jpg"), phone.tree().keys)
  }

  @Test
  fun `takes a link as a link`() {
    val outside = card.file("outside/a.jpg").parent
    val folder = Files.createDirectory(phone.resolve("Trip"))
    Files.createSymbolicLink(folder.resolve("link"), outside)
    Files.createSymbolicLink(folder.resolve("circle"), folder)
    val copies = Files.createDirectory(phone.resolve("Copies"))
    runBlocking { work().bring(folder, copies, Deed.COPY) }
    assertEquals(outside, Files.readSymbolicLink(copies.resolve("Trip/link")))
    runBlocking { work().delete(folder) }
    assertTrue(Files.notExists(folder))
    assertEquals(setOf("outside/a.jpg"), card.tree().keys)
  }

  @Test
  fun `leaves out the data of the app and says so`() {
    val key = phone.file("Android/data/own/key.txt")
    phone.file("Android/data/other/a.txt")
    val android = phone.resolve("Android")
    val copies = Files.createDirectory(phone.resolve("Copies"))
    val closed = listOf(key.parent)
    runBlocking { work(closed).bring(android, card, Deed.COPY) }
    assertEquals(setOf("Android/data/other/a.txt"), card.tree().keys)
    assertEquals(mapOf("own" to Trouble.DENIED), watcher.failures)
    runBlocking { work(closed).trash(android) }
    assertEquals(Trouble.DENIED, watcher.failures["Android"])
    runBlocking {
      work(closed).bring(android, copies, Deed.MOVE)
      work(closed).delete(android)
    }
    assertEquals(setOf("Android/data/own/key.txt", "Copies/Android/data/other/a.txt"), phone.tree().keys)
  }

  @Test
  fun `forgets where a thing was when it is moved out of the trash`() {
    runBlocking {
      work().trash(phone.file("a.jpg"))
      work().bring(phone.resolve(".Trash/files/a.jpg"), phone, Deed.MOVE)
    }
    assertEquals(setOf("a.jpg"), phone.tree().keys)
  }

  private fun inTrash(name: String, volume: Path = phone) = volume.resolve(".Trash/files/$name")

  @Test
  fun `puts a thing back, also when its folder is gone, and into the trash again`() {
    val trip = phone.file("Trip/50% off/a.jpg").parent.parent
    runBlocking { work().trash(phone.resolve("Trip/50% off")) }
    Files.delete(trip)
    val before = phone.tree()
    val work = work()
    runBlocking { work.putBack(inTrash("50% off")) }
    assertEquals(mapOf("Trip/50% off/a.jpg" to "Trip/50% off/a.jpg"), phone.tree())
    work.takenBack()
    assertEquals(before, phone.tree())
    assertTrue(Files.notExists(trip))
    assertEquals(emptyMap<String, Trouble>(), watcher.failures)
  }

  @Test
  fun `puts back one file out of a folder in the trash`() {
    val trip = phone.file("Trip/a.jpg").parent
    phone.file("Trip/day/b.jpg")
    runBlocking {
      work().trash(trip)
      work().putBack(inTrash("Trip/day/b.jpg"))
    }
    assertEquals(setOf("Trip/day/b.jpg", ".Trash/files/Trip/a.jpg", ".Trash/info/Trip.trashinfo"), phone.tree().keys)
  }

  @Test
  fun `asks when the old name is taken, and gives back the old name of a numbered one`() {
    runBlocking {
      work().trash(phone.file("a.jpg", "first"))
      work().trash(phone.file("Trip/a.jpg", "second"))
    }
    phone.file("a.jpg", "new")
    watcher.answer = WhenThere.SKIP
    runBlocking {
      work().putBack(inTrash("a.jpg"))
      work().putBack(inTrash("a (2).jpg"))
    }
    assertEquals(listOf("a.jpg"), watcher.questions)
    assertEquals(mapOf("a.jpg" to "new", "Trip/a.jpg" to "second"), phone.tree().filterKeys { !it.startsWith(".Trash") })
    assertTrue(Files.exists(phone.resolve(".Trash/info/a.jpg.trashinfo")))
    watcher.answer = WhenThere.BOTH
    runBlocking { work().putBack(inTrash("a.jpg")) }
    assertEquals(mapOf("a.jpg" to "new", "a (2).jpg" to "first", "Trip/a.jpg" to "second"), phone.tree())
  }

  @Test
  fun `leaves in the trash what has no old place`() {
    val away = disk.root.toPath().resolve("another card/a.jpg")
    val notes = mapOf(
      "no note.jpg" to null,
      "no path.jpg" to "[Trash Info]\n",
      "wrong.jpg" to "[Trash Info]\nPath=%00\n",
      "whole.jpg" to "[Trash Info]\nPath=.\n",
      "trash.jpg" to "[Trash Info]\nPath=.Trash/files/b.jpg\n",
      "closed.jpg" to "[Trash Info]\nPath=Android/data/own/a.jpg\n",
      "outside.jpg" to "[Trash Info]\nPath=../../a.jpg\n",
      "gone.jpg" to "[Trash Info]\nPath=$away\n",
    )
    phone.file("Android/data/own/key.txt")
    for ((name, note) in notes) {
      phone.file(".Trash/files/$name")
      if (note != null) phone.file(".Trash/info/$name.trashinfo", note)
    }
    val before = phone.tree()
    val trashOf = { item: Path -> if (item.startsWith(phone)) Trash(phone) else null }
    val work = FileWork(watcher, trashOf, ClosedFolders(listOf(phone.resolve("Android/data/own"))))
    runBlocking { for (name in notes.keys) work.putBack(inTrash(name)) }
    val gone = mapOf("closed.jpg" to Trouble.DENIED, "outside.jpg" to Trouble.GONE, "gone.jpg" to Trouble.GONE)
    assertEquals(notes.keys.associateWith { gone[it] ?: Trouble.NO_ORIGIN }, watcher.failures)
    assertEquals(before, phone.tree())
    assertEquals(emptyList<Step>(), work.steps)
  }

  @Test
  fun `knows the old place again when a move out of the trash is undone`() {
    runBlocking { work().trash(phone.file("Trip/a.jpg")) }
    val before = phone.tree()
    val work = work()
    runBlocking { work.bring(inTrash("a.jpg"), card, Deed.MOVE) }
    assertEquals(emptyMap<String, String>(), phone.tree())
    work.takenBack()
    assertEquals(before, phone.tree())
  }

  @Test
  fun `keeps in the trash where a thing was`() {
    val first = phone.file("Trip/50% off.jpg", "first")
    val second = phone.file("50% off.jpg", "second")
    val work = work()
    runBlocking {
      work.trash(first)
      work.trash(second)
    }
    val tree = phone.tree()
    assertEquals("first", tree[".Trash/files/50% off.jpg"])
    assertEquals("second", tree[".Trash/files/50% off (2).jpg"])
    assertEquals(
      "[Trash Info]\nPath=Trip/50%25%20off.jpg\nDeletionDate=2026-12-28T01:02:03\n",
      tree[".Trash/info/50% off.jpg.trashinfo"],
    )
    work.takenBack()
    assertEquals(mapOf("Trip/50% off.jpg" to "first", "50% off.jpg" to "second"), phone.tree())
  }

  @Test
  fun `deletes out of the trash with its note, and never the trash itself or a whole volume`() {
    runBlocking { work().trash(phone.file("a.jpg")) }
    runBlocking {
      work().delete(phone)
      work().trash(phone)
    }
    assertEquals(mapOf("phone" to Trouble.UNSUPPORTED), watcher.failures)
    runBlocking { work().delete(phone.resolve(".Trash/files/a.jpg")) }
    assertEquals(emptyMap<String, String>(), phone.tree())
  }

  @Test
  fun `undo leaves alone what changed since`() {
    val work = work()
    runBlocking { work.bring(phone.file("a.jpg"), card, Deed.COPY) }
    card.file("a.jpg", "written by the owner")
    work.takenBack()
    assertEquals(mapOf("a.jpg" to "written by the owner"), card.tree())
    assertEquals(mapOf("a.jpg" to Trouble.STALE), watcher.failures)
  }

  @Test
  fun `one thing that fails does not stop the others`() {
    val folder = Files.createDirectory(card.resolve("Trip"))
    runBlocking {
      val work = work()
      work.bring(phone.resolve("away.jpg"), folder, Deed.COPY)
      work.bring(phone.file("a.jpg"), folder, Deed.COPY)
    }
    assertEquals(mapOf("away.jpg" to Trouble.MISSING), watcher.failures)
    assertEquals(setOf("Trip/a.jpg"), card.tree().keys)
  }

  @Test
  fun `a stopped move leaves every file whole and in one place`() {
    val trip = phone.file("Trip/a.jpg").parent
    phone.file("Trip/b.jpg")
    var copies = 0
    watcher.onCopied = { if (++copies == 2) throw CancellationException("stopped") }
    assertThrows(CancellationException::class.java) { runBlocking { work().bring(trip, card, Deed.MOVE) } }
    val everything = phone.tree().toList() + card.tree().toList()
    assertEquals(listOf("Trip/a.jpg" to "Trip/a.jpg", "Trip/b.jpg" to "Trip/b.jpg"), everything.sortedBy { it.first })
    assertEquals(1, card.tree().size)
  }

  @Test
  fun `a full disk ends the work and says so`() {
    watcher.onCopied = { throw IOException("write failed: No space left on device") }
    val refusal = assertThrows(ExplorerException::class.java) {
      runBlocking { work().bring(phone.file("Trip/a.jpg").parent, card, Deed.MOVE) }
    }
    assertEquals(Trouble.FULL, refusal.trouble)
    assertEquals(setOf("Trip/a.jpg"), phone.tree().keys)
    assertEquals(emptySet<String>(), card.tree().keys)
  }
}
