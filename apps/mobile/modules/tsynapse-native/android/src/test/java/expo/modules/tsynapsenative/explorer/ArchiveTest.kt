package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.ByteArrayOutputStream
import java.io.File
import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.nio.charset.Charset
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream

private const val PLACE = "storage"
private const val PATIENCE = 20_000L
private const val HEAD = 0x02014b50
private const val MOMENT = 1_700_000_000_000L

@RunWith(RobolectricTestRunner::class)
class ArchiveTest {
  @get:Rule val disk = TemporaryFolder()

  @get:Rule val looks = TemporaryFolder()

  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
  private lateinit var explorer: Explorer
  private lateinit var jobs: ExplorerJobs

  @Before
  fun begin() {
    val place = Place(PLACE, PlaceKind.STORAGE, disk.root.toPath())
    val types = mapOf("jpg" to "image/jpeg", "mp4" to "video/mp4")
    val places = object : Places {
      override fun all() = listOf(place)

      override fun closed() = listOf(disk.root.toPath().resolve("Android/data/own"))
    }
    explorer = Explorer(places, ::asPeopleCount, { types[it.substringAfterLast('.')] }, scope, looks.root)
    jobs = ExplorerJobs(explorer, PartNotes(File(looks.root, "notes")), scope)
  }

  @After
  fun end() = scope.cancel()

  private fun zip(vararg names: String, letters: Charset = Charsets.UTF_8): ByteArray {
    val bytes = ByteArrayOutputStream()
    ZipOutputStream(bytes, letters).use { zip ->
      for (name in names) {
        zip.putNextEntry(ZipEntry(name).apply { time = MOMENT })
        if (!name.endsWith("/")) zip.write("in $name".toByteArray())
        zip.closeEntry()
      }
    }
    return bytes.toByteArray()
  }

  private fun ByteArray.headsChanged(change: ByteBuffer.(at: Int) -> Unit) = apply {
    val bytes = ByteBuffer.wrap(this).order(ByteOrder.LITTLE_ENDIAN)
    for (at in 0..size - Int.SIZE_BYTES) if (bytes.getInt(at) == HEAD) bytes.change(at)
  }

  private fun ByteArray.renamed(from: String, to: String): ByteArray =
    String(this, Charsets.ISO_8859_1).replace(from, to).toByteArray(Charsets.ISO_8859_1)

  private fun put(name: String, content: ByteArray) = File(disk.root, name).apply { writeBytes(content) }

  private fun at(path: String) = ItemAt(PLACE, path)

  private fun list(path: String, search: String = "") = runBlocking { explorer.list(FolderWish(PLACE, path, search = search)) }

  private fun names(path: String) = list(path).items.map(Entry::name)

  private fun troubleOf(work: suspend () -> Unit): Trouble =
    assertThrows(ExplorerException::class.java) { runBlocking { work() } }.trouble

  private fun troubleIn(content: ByteArray): Trouble {
    put("evil.zip", content)
    val seen = troubleOf { explorer.list(FolderWish(PLACE, "evil.zip")) }
    val job = done(NewJob(JobKind.UNZIP, listOf(at("evil.zip")), at("")))
    assertEquals(JobState.FAILED to seen, job.state to job.problems.single().trouble)
    assertEquals(listOf("evil.zip"), disk.root.list().orEmpty().toList())
    return seen
  }

  private fun over(job: ExplorerJob) = runBlocking {
    withTimeout(PATIENCE) { jobs.state.mapNotNull { it[job.id] }.first { it.endedAt != null } }
  }

  private fun done(wish: NewJob) = over(runBlocking { jobs.start(wish) })

  @Test
  fun `shows an archive like a folder`() {
    put("Trip.zip", zip("b.txt", "day/2.jpg", "day/10.jpg", "day/deep/x.mp4", "a.txt"))
    val inZip = names("").map { it to list("").items.single().isArchive }
    assertEquals(listOf("Trip.zip" to true), inZip)
    val folder = list("Trip.zip")
    assertEquals(listOf("day", "a.txt", "b.txt"), folder.items.map(Entry::name))
    assertEquals(listOf("Trip.zip", false), listOf(folder.archive?.path, folder.canWrite))
    assertEquals(8L to MOMENT, folder.items[1].let { it.sizeBytes to it.changedAt })
    val inside = list("Trip.zip/day")
    assertEquals(listOf("deep" to false, "2.jpg" to true, "10.jpg" to true), inside.items.map { it.name to it.hasThumbnail })
    assertEquals("Trip.zip", inside.archive?.path)
    assertEquals(listOf(false), list("Trip.zip/day/deep").items.map(Entry::hasThumbnail))
    assertEquals(listOf("2.jpg"), list("Trip.zip/day", search = "2").items.map(Entry::name))
    assertNull(list("").archive)
    assertEquals(Trouble.MISSING, troubleOf { explorer.list(FolderWish(PLACE, "Trip.zip/no")) })
    assertEquals(Trouble.UNSUPPORTED, troubleOf { explorer.list(FolderWish(PLACE, "Trip.zip/a.txt")) })
  }

  @Test
  fun `a folder with the ending of an archive stays a folder`() {
    File(disk.root, "old.zip").mkdir()
    File(disk.root, "old.zip/a.txt").writeText("a")
    assertEquals(listOf("a.txt"), names("old.zip"))
    assertEquals(listOf(null, true), list("old.zip").let { listOf(it.archive, it.canWrite) })
    assertFalse(list("").items.single().isArchive)
  }

  @Test
  fun `a changed archive is read again`() {
    put("Trip.zip", zip("a.txt"))
    assertEquals(listOf("a.txt"), names("Trip.zip"))
    put("Trip.zip", zip("a.txt", "b.txt"))
    assertEquals(listOf("a.txt", "b.txt"), names("Trip.zip"))
  }

  @Test
  fun `no name leads out of an archive`() {
    for (name in listOf("../out.txt", "a/../../out.txt", "/out.txt", "a//b.txt", "a/./b.txt")) {
      assertEquals(name, Trouble.DAMAGED, troubleIn(zip("good.txt", name)))
    }
    assertEquals(Trouble.BAD_NAME, troubleOf { explorer.list(FolderWish(PLACE, "evil.zip/../..")) })
  }

  @Test
  fun `a link is no way to anywhere`() {
    val content = zip("good.txt", "way", "way/a.txt").headsChanged { at ->
      if (getShort(at + 28).toInt() == "way".length) putShort(at + 4, 0x31e).putInt(at + 38, 0xa1ff shl 16)
    }
    put("evil.zip", content)
    assertEquals(listOf("good.txt" to EntryKind.FILE, "way" to EntryKind.LINK), list("evil.zip").items.map { it.name to it.kind })
    val job = done(NewJob(JobKind.UNZIP, listOf(at("evil.zip")), at("")))
    assertEquals(JobState.DONE to 2, job.state to job.problemCount)
    assertEquals(listOf("good.txt"), names("evil"))
  }

  @Test
  fun `a locked zip says so`() {
    assertEquals(Trouble.LOCKED, troubleIn(zip("a.txt").headsChanged { putShort(it + 8, 1) }))
  }

  @Test
  fun `a broken zip says so`() {
    val whole = zip("a.txt", "b.txt")
    assertEquals(Trouble.DAMAGED, troubleIn(whole.copyOf(whole.size / 2)))
    assertEquals(Trouble.DAMAGED, troubleIn("this is no archive".toByteArray()))
    assertEquals(Trouble.DAMAGED, troubleIn(ByteArray(0)))
    assertEquals(Trouble.DAMAGED, troubleIn(zip("a.txt", "b.txt").headsChanged { putInt(it + 20, 1_000) }))
  }

  @Test
  fun `a file that is not what the list says does not stay`() {
    put("evil.zip", zip("a.txt", "b.txt").headsChanged { if (get(it + 46) == 'b'.code.toByte()) putInt(it + 16, 7) })
    val job = done(NewJob(JobKind.UNZIP, listOf(at("evil.zip")), at("")))
    assertEquals(listOf("b.txt" to Trouble.DAMAGED), job.problems.map { it.path to it.trouble })
    assertEquals(listOf("a.txt"), File(disk.root, "evil").list().orEmpty().toList())
  }

  @Test
  fun `a small archive cannot become a large one`() {
    val huge = Int.MAX_VALUE
    put("evil.zip", zip("a.txt").headsChanged { putInt(it + 24, huge) })
    assertEquals(Trouble.TOO_LARGE, troubleOf { explorer.show(PLACE, "evil.zip/a.txt") })
    put("evil.zip", zip("a.txt").headsChanged { putInt(it + 24, 2) })
    assertEquals(Trouble.DAMAGED, troubleOf { explorer.show(PLACE, "evil.zip/a.txt") })
    assertEquals(emptyList<String>(), looks.root.list().orEmpty().toList())
  }

  @Test
  fun `an archive with too many entries stays closed`() {
    val bytes = ByteArrayOutputStream()
    ZipOutputStream(bytes).use { zip -> repeat(MOST_PACKED + 1) { zip.putNextEntry(ZipEntry("$it")) } }
    assertEquals(Trouble.TOO_LARGE, troubleIn(bytes.toByteArray()))
    assertEquals(Trouble.TOO_LARGE, troubleIn(zip(*Array(600) { n -> "$n/" + List(190) { "d" }.joinToString("/") })))
  }

  @Test
  fun `the first of two with the same name counts, and letters matter`() {
    put("evil.zip", zip("a.txt", "b.txt", "A.txt").renamed("b.txt", "a.txt"))
    assertEquals(listOf("A.txt", "a.txt"), names("evil.zip").sorted())
    val job = done(NewJob(JobKind.UNZIP, listOf(at("evil.zip")), at("")))
    assertTrue(job.problems.any { it.trouble == Trouble.EXISTS })
    assertEquals("in A.txt", File(disk.root, "evil/A.txt").readText())
  }

  @Test
  fun `says how many entries are not shown, and why`() {
    val tooLong = List(DEEPEST + 1) { "d" }.joinToString("/")
    put("evil.zip", zip("day/a.txt", "b.txt", "c.txt").renamed("c.txt", "b.txt"))
    assertEquals(NotShown(1, "twice"), list("evil.zip").archive?.notShown)
    assertEquals(mapOf("count" to 1, "why" to "twice"), list("evil.zip").toMap()["notShown"])
    assertNull(list("evil.zip/day").archive?.notShown)
    put("evil.zip", zip("a.txt", tooLong, "$tooLong/e"))
    assertEquals(NotShown(2, "too_long"), list("evil.zip").archive?.notShown)
    put("evil.zip", zip("a.txt", "b.txt", tooLong).renamed("b.txt", "a.txt"))
    assertEquals(NotShown(2, "several"), list("evil.zip").archive?.notShown)
    put("evil.zip", zip("a.txt"))
    assertNull(list("evil.zip").archive?.notShown)
    assertEquals(Trouble.DAMAGED, troubleIn(zip(tooLong)))
  }

  @Test
  fun `names in letters of an old computer still open`() {
    put("old.zip", zip("n\u0084me.txt", letters = Charsets.ISO_8859_1))
    val name = names("old.zip").single()
    done(NewJob(JobKind.COPY, listOf(at("old.zip/$name")), at("")))
    assertEquals("in n\u0084me.txt", File(disk.root, name).readText())
  }

  @Test
  fun `copies single things out, asks for a taken name, and takes it back`() {
    put("Trip.zip", zip("a.txt", "day/b.txt", "day/c.txt"))
    File(disk.root, "Copies").mkdir()
    val wish = NewJob(JobKind.COPY, listOf(at("Trip.zip/day"), at("Trip.zip/a.txt")), at("Copies"))
    val job = done(wish)
    assertEquals(listOf(JobState.DONE, 3, 3, job.bytes), listOf(job.state, job.files, job.doneFiles, job.doneBytes))
    assertEquals("in day/b.txt", File(disk.root, "Copies/day/b.txt").readText())
    assertEquals(MOMENT, File(disk.root, "Copies/a.txt").lastModified())
    val again = runBlocking {
      val started = jobs.start(wish.copy(items = listOf(at("Trip.zip/a.txt"))))
      val asking = withTimeout(PATIENCE) { jobs.state.mapNotNull { it[started.id] }.first { it.question != null } }
      assertEquals(listOf("a.txt", 8L, 8L), asking.question?.let { listOf(it.name, it.here.sizeBytes, it.there.sizeBytes) })
      jobs.answer(started.id, WhenThere.BOTH, false)
      over(started)
    }
    assertEquals(listOf("a (2).txt", "a.txt", "day"), File(disk.root, "Copies").list().orEmpty().sorted())
    for (before in listOf(again, job)) over(runBlocking { jobs.undo(before.id) })
    assertEquals(emptyList<String>(), File(disk.root, "Copies").list().orEmpty().toList())
  }

  @Test
  fun `an archive brings nothing into the data of the app`() {
    put("evil.zip", zip("Android/data/own/key.txt", "Android/data/other/a.txt"))
    File(disk.root, "Android/data/own").mkdirs()
    val wish = NewJob(JobKind.COPY, listOf(at("evil.zip/Android")), at(""), whenThere = WhenThere.REPLACE)
    assertEquals(listOf(Trouble.DENIED), done(wish).problems.map(Problem::trouble))
    assertEquals(emptyList<String>(), File(disk.root, "Android/data/own").list().orEmpty().toList())
    assertTrue(File(disk.root, "Android/data/other/a.txt").exists())
  }

  @Test
  fun `copies all of a folder inside`() {
    put("Trip.zip", zip("day/b.txt", "day/c.txt", "day/.hidden", "day/d.jpg"))
    File(disk.root, "Copies").mkdir()
    val all = AllIn(at("Trip.zip/day"), seenAt = 0, except = listOf("c.txt"))
    done(NewJob(JobKind.COPY, emptyList(), at("Copies"), allIn = all))
    assertEquals(listOf("b.txt", "d.jpg"), File(disk.root, "Copies").list().orEmpty().sorted())
  }

  @Test
  fun `unpacks beside it under a free name and takes it back`() {
    put("Trip.zip", zip("a.txt", "day/", "day/b.txt", "empty/"))
    File(disk.root, "Trip").mkdir()
    val job = done(NewJob(JobKind.UNZIP, listOf(at("Trip.zip")), at("")))
    assertEquals(JobState.DONE to 0, job.state to job.problemCount)
    assertEquals("in day/b.txt", File(disk.root, "Trip (2)/day/b.txt").readText())
    assertTrue(File(disk.root, "Trip (2)/empty").isDirectory)
    assertTrue(over(runBlocking { jobs.undo(job.id) }).state == JobState.DONE)
    assertFalse(File(disk.root, "Trip (2)").exists())
    assertTrue(File(disk.root, "Trip.zip").exists())
  }

  @Test
  fun `nothing changes inside of an archive`() {
    val content = zip("a.txt", "day/b.txt")
    put("Trip.zip", content)
    put("c.txt", ByteArray(1))
    val inside = listOf(at("Trip.zip/a.txt"))
    val refused = listOf<suspend () -> Unit>(
      { explorer.makeFolder(PLACE, "Trip.zip", "new") },
      { explorer.makeFolder(PLACE, "Trip.zip/day", "new") },
      { explorer.rename(PLACE, "Trip.zip/a.txt", "b.txt") },
      { jobs.start(NewJob(JobKind.TRASH, inside)) },
      { jobs.start(NewJob(JobKind.DELETE, inside)) },
      { jobs.start(NewJob(JobKind.MOVE, inside, at(""))) },
      { jobs.start(NewJob(JobKind.COPY, listOf(at("c.txt")), at("Trip.zip/day"))) },
    )
    refused.forEach { assertEquals(Trouble.UNSUPPORTED, troubleOf(it)) }
    assertArrayEquals(content, File(disk.root, "Trip.zip").readBytes())
    assertFalse(runBlocking { explorer.look(PLACE, "Trip.zip/a.txt") }.canWrite)
    assertTrue(runBlocking { explorer.look(PLACE, "Trip.zip") }.entry.isArchive)
  }

  @Test
  fun `one file is unpacked for a look, once and beside nothing`() = runBlocking {
    put("Trip.zip", zip("a.txt", "p.jpg"))
    val shown = explorer.show(PLACE, "Trip.zip/a.txt").toFile()
    assertEquals(looks.root to "in a.txt", shown.parentFile to shown.readText())
    assertEquals(shown, explorer.show(PLACE, "Trip.zip/a.txt").toFile())
    assertEquals("in p.jpg", explorer.picture(PLACE, "Trip.zip/p.jpg")?.let(::String))
    assertNull(explorer.picture(PLACE, "Trip.zip/a.txt"))
    assertEquals(listOf(shown), looks.root.listFiles().orEmpty().toList())
    assertEquals(listOf("Trip.zip"), disk.root.list().orEmpty().toList())
    shown.setLastModified(1)
    explorer.show(PLACE, "Trip.zip/p.jpg")
    assertFalse(shown.exists())
  }
}
