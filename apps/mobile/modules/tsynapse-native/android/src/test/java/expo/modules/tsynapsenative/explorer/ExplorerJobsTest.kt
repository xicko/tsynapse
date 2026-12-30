package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.mapNotNull
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.yield
import org.junit.After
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
import java.io.File
import java.nio.file.Files
import java.util.concurrent.TimeUnit
import kotlin.time.Duration.Companion.seconds

private const val PLACE = "storage"
private const val PATIENCE = 10_000L

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
class ExplorerJobsTest {
  @get:Rule val disk = TemporaryFolder()

  @get:Rule val notes = TemporaryFolder()

  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
  private var time = 1_000L
  private lateinit var explorer: Explorer
  private lateinit var jobs: ExplorerJobs

  @Before
  fun begin() {
    val place = Place(PLACE, PlaceKind.STORAGE, disk.root.toPath())
    explorer = Explorer({ listOf(place) }, ::asPeopleCount, { null }, scope, notes.root)
    jobs = ExplorerJobs(explorer, PartNotes(notes.root), scope) { time }
  }

  @After
  fun end() = scope.cancel()

  private fun file(path: String, content: String = path) = File(disk.root, path).apply {
    parentFile?.mkdirs()
    writeText(content)
  }

  private fun at(path: String) = ItemAt(PLACE, path)

  private suspend fun reached(id: String, isReached: (ExplorerJob) -> Boolean): ExplorerJob = withTimeout(PATIENCE) {
    jobs.state.mapNotNull { it[id] }.first(isReached)
  }

  private suspend fun over(job: ExplorerJob) = reached(job.id) { it.endedAt != null }

  @Test
  fun `copies and counts, and takes it back`() = runBlocking {
    file("Trip/a.jpg", "12345")
    file("Trip/day/b.jpg", "123")
    File(disk.root, "Copies").mkdir()
    val job = over(jobs.start(NewJob(JobKind.COPY, listOf(at("Trip")), at("Copies"))))
    assertEquals(JobState.DONE, job.state)
    assertEquals(2 to 2, job.files to job.doneFiles)
    assertEquals(8L to 8L, job.bytes to job.doneBytes)
    assertTrue(job.canUndo)
    val undone = over(jobs.undo(job.id))
    assertEquals(JobState.DONE, undone.state)
    assertFalse(File(disk.root, "Copies/Trip").exists())
    assertFalse(jobs.state.value.getValue(job.id).canUndo)
    assertTrue(File(disk.root, "Trip/day/b.jpg").exists())
  }

  @Test
  fun `asks, and the answer can count for all`() = runBlocking {
    for (name in listOf("a.jpg", "b.jpg", "c.jpg")) {
      file(name, "new")
      file("Trip/$name", "old")
    }
    val items = listOf(at("a.jpg"), at("b.jpg"), at("c.jpg"))
    val job = jobs.start(NewJob(JobKind.MOVE, items, at("Trip")))
    val asked = reached(job.id) { it.state == JobState.ASKS }
    assertEquals("a.jpg", asked.question?.name)
    jobs.answer(job.id, WhenThere.SKIP, isForAll = false)
    assertEquals("b.jpg", reached(job.id) { it.question?.name == "b.jpg" }.question?.name)
    jobs.answer(job.id, WhenThere.REPLACE, isForAll = true)
    val ended = over(job)
    assertEquals(JobState.DONE, ended.state)
    assertNull(ended.question)
    assertEquals(listOf("old", "new", "new"), listOf("a", "b", "c").map { File(disk.root, "Trip/$it.jpg").readText() })
    assertTrue(File(disk.root, "a.jpg").exists())
  }

  @Test
  fun `puts back out of the trash, asks for a taken name, and can be undone`() = runBlocking {
    file("a.jpg", "old")
    file("Trip/b.jpg")
    over(jobs.start(NewJob(JobKind.TRASH, listOf(at("a.jpg"), at("Trip")))))
    file("a.jpg", "new")
    file(".Trash/files/c.jpg")
    val items = listOf("a.jpg", "Trip", "c.jpg").map { at(".Trash/files/$it") }
    val job = jobs.start(NewJob(JobKind.RESTORE, items))
    assertEquals("a.jpg", reached(job.id) { it.state == JobState.ASKS }.question?.name)
    jobs.answer(job.id, WhenThere.BOTH, isForAll = false)
    val ended = over(job)
    assertEquals(JobState.DONE, ended.state)
    assertEquals(listOf(Problem("c.jpg", Trouble.NO_ORIGIN, "Nobody noted where it was.")), ended.problems)
    assertEquals(listOf("new", "old"), listOf("a.jpg", "a (2).jpg").map { File(disk.root, it).readText() })
    assertTrue(File(disk.root, "Trip/b.jpg").exists())
    assertTrue(ended.canUndo)
    over(jobs.undo(job.id))
    assertEquals(setOf("a.jpg", "Trip", "c.jpg"), File(disk.root, ".Trash/files").list()?.toSet())
    assertEquals(setOf("a.jpg.trashinfo", "Trip.trashinfo"), File(disk.root, ".Trash/info").list()?.toSet())
  }

  @Test
  fun `stops while it asks and while it waits`() = runBlocking {
    file("a.jpg")
    file("Trip/a.jpg")
    val wish = NewJob(JobKind.COPY, listOf(at("a.jpg")), at("Trip"))
    val asking = List(2) { jobs.start(wish) }
    asking.forEach { job -> reached(job.id) { it.state == JobState.ASKS } }
    val waiting = jobs.start(wish)
    assertEquals(JobState.WAITING, jobs.state.value.getValue(waiting.id).state)
    jobs.stop(waiting.id)
    assertEquals(JobState.STOPPED, over(waiting).state)
    asking.forEach { jobs.stop(it.id) }
    asking.forEach { assertEquals(JobState.STOPPED, over(it).state) }
    val next = jobs.start(wish.copy(whenThere = WhenThere.BOTH))
    assertEquals(JobState.DONE, over(next).state)
    assertTrue(File(disk.root, "Trip/a (2).jpg").exists())
  }

  @Test
  fun `asks to stay awake only for work that takes long`() = runBlocking {
    file("a.jpg")
    file("Trip/a.jpg")
    val clock = TestScope()
    var asked = 0
    val slow = ExplorerJobs(explorer, PartNotes(notes.root), clock, { asked++ })
    val wish = NewJob(JobKind.COPY, listOf(at("a.jpg")), at("Trip"))
    val asking = List(2) { slow.start(wish) }
    withTimeout(PATIENCE) { slow.state.first { jobs -> asking.all { jobs[it.id]?.state == JobState.ASKS } } }
    clock.advanceTimeBy(3.seconds)
    assertEquals(0, asked)
    val waiting = slow.start(wish)
    clock.advanceTimeBy(1.seconds)
    assertEquals(0, asked)
    clock.advanceTimeBy(2.seconds)
    assertEquals(1, asked)
    (asking + waiting).forEach { slow.stopIfThere(it.id) }
  }

  @Test
  fun `says what failed and goes on`() = runBlocking {
    file("a.jpg")
    val mixed = over(jobs.start(NewJob(JobKind.TRASH, listOf(at("away.jpg"), at("a.jpg")))))
    assertEquals(JobState.DONE, mixed.state)
    assertEquals(listOf(Problem("away.jpg", Trouble.MISSING, "It is not there any more.")), mixed.problems)
    val nothing = over(jobs.start(NewJob(JobKind.TRASH, List(25) { at("away$it.jpg") })))
    assertEquals(JobState.FAILED, nothing.state)
    assertEquals(listOf(20, 25), listOf(nothing.problems.size, nothing.problemCount))
    assertFalse(nothing.canUndo)
  }

  @Test
  fun `measures a folder without following a link`() = runBlocking {
    file("Trip/a.jpg", "12345")
    Files.createSymbolicLink(File(disk.root, "Trip/circle").toPath(), disk.root.toPath())
    val job = over(jobs.start(NewJob(JobKind.MEASURE, listOf(at("Trip")))))
    assertEquals(2 to 5L, job.files to job.bytes)
  }

  @Test
  fun `takes everything in a folder but what was left out or came later`() = runBlocking {
    for (name in listOf("a.jpg", "b.jpg", "c.jpg", "a.txt", ".hidden.jpg")) file("Trip/$name")
    val later = File(disk.root, "Trip/later.jpg")
    val seenAt = System.currentTimeMillis()
    withTimeout(PATIENCE) { while (System.currentTimeMillis() <= seenAt + 20) delay(1) }
    later.writeText("came later")
    later.setLastModified(1_000)
    val all = AllIn(at("Trip"), seenAt, search = "jpg", except = listOf("b.jpg"))
    val job = over(jobs.start(NewJob(JobKind.DELETE, emptyList(), allIn = all)))
    assertEquals(2, job.itemCount)
    assertEquals(setOf("b.jpg", "a.txt", ".hidden.jpg", "later.jpg"), File(disk.root, "Trip").list()?.toSet())
  }

  @Test
  fun `removes a half file of an app that was ended, and nothing else`() = runBlocking {
    val half = file("Trip/${nameOfPart()}")
    val running = PartNotes(notes.root).apply { begin(half.toPath()) }
    val photo = file("Trip/a.jpg")
    File(notes.root, "a.jpg").writeText(photo.path)
    val onACard = File(disk.root, "card/${nameOfPart()}")
    running.begin(onACard.toPath())
    jobs.all()
    assertFalse(half.exists())
    assertTrue(photo.exists())
    assertEquals(listOf(onACard.name), notes.root.list()?.toList())
  }

  @Test
  fun `tells which jobs changed`() = runBlocking {
    file("a.jpg")
    val told = CompletableDeferred<String>()
    val listening = launch { jobs.tellChanges(told::complete) }
    yield()
    val job = jobs.start(NewJob(JobKind.TRASH, listOf(at("a.jpg"))))
    assertEquals(job.id, withTimeout(PATIENCE) { told.await() })
    listening.cancel()
  }

  @Test
  fun `refuses a whole place, no folder and too many things`() {
    file("a.jpg")
    val wrong = listOf(
      NewJob(JobKind.TRASH, listOf(at(""))),
      NewJob(JobKind.RESTORE, listOf(at(""))),
      NewJob(JobKind.MOVE, listOf(at("")), at("")),
      NewJob(JobKind.COPY, listOf(at("a.jpg"))),
      NewJob(JobKind.COPY, listOf(at("a.jpg")), at("a.jpg")),
      NewJob(JobKind.DELETE, emptyList()),
      NewJob(JobKind.DELETE, List(1_001) { at("a.jpg") }),
    )
    for (wish in wrong) {
      val refusal = assertThrows(ExplorerException::class.java) { runBlocking { jobs.start(wish) } }
      assertEquals(Trouble.UNSUPPORTED, refusal.trouble)
    }
    assertTrue(jobs.state.value.isEmpty())
  }

  @Test
  fun `forgets a job after a day`() = runBlocking {
    file("a.jpg")
    val job = over(jobs.start(NewJob(JobKind.TRASH, listOf(at("a.jpg")))))
    time += TimeUnit.HOURS.toMillis(23)
    assertEquals(listOf(job.id), jobs.all().map(ExplorerJob::id))
    time += TimeUnit.HOURS.toMillis(2)
    assertTrue(jobs.all().isEmpty())
    val refusal = runCatching { jobs.undo(job.id) }.exceptionOrNull()
    assertEquals(Trouble.MISSING, (refusal as ExplorerException).trouble)
  }

  @Test
  fun `makes a folder and gives a new name`() = runBlocking {
    assertEquals(EntryKind.FOLDER, explorer.makeFolder(PLACE, "", "Trip").kind)
    file("Trip/a.jpg")
    file("Trip/b.jpg")
    assertEquals("c.jpg", explorer.rename(PLACE, "Trip/a.jpg", "c.jpg").name)
    assertEquals(setOf("b.jpg", "c.jpg"), File(disk.root, "Trip").list()?.toSet())
    val refused = mapOf(
      Trouble.EXISTS to suspend { explorer.rename(PLACE, "Trip/c.jpg", "b.jpg") },
      Trouble.BAD_NAME to suspend { explorer.rename(PLACE, "", "x") },
      Trouble.MISSING to suspend { explorer.rename(PLACE, "Trip/away.jpg", "x") },
    )
    for (name in listOf("../c.jpg", "a/b", "..", "")) {
      val refusal = runCatching { explorer.rename(PLACE, "Trip/c.jpg", name) }.exceptionOrNull()
      assertEquals(name, Trouble.BAD_NAME, (refusal as ExplorerException).trouble)
    }
    for ((trouble, work) in refused) {
      assertEquals(trouble, (runCatching { work() }.exceptionOrNull() as ExplorerException).trouble)
    }
    val again = runCatching { explorer.makeFolder(PLACE, "", "Trip") }.exceptionOrNull()
    assertEquals(Trouble.EXISTS, (again as ExplorerException).trouble)
  }
}
