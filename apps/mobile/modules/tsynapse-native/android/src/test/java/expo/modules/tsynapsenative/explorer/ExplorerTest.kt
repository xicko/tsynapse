package expo.modules.tsynapsenative.explorer

import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.nio.file.Files
import java.nio.file.Path
import java.nio.file.attribute.FileTime
import kotlin.time.Duration.Companion.minutes

private const val PLACE = "storage"

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
class ExplorerTest {
  @get:Rule val disk = TemporaryFolder()

  @get:Rule val looks = TemporaryFolder()

  private val time = TestScope()
  private var state = PlaceState.READY
  private val root: Path
    get() = disk.root.toPath()

  private fun explorer() = Explorer(
    places = { listOf(Place(PLACE, PlaceKind.STORAGE, root, state = state)) },
    names = ::asPeopleCount,
    typeOf = { name -> mapOf("jpg" to "image/jpeg", "txt" to "text/plain")[name.substringAfterLast('.', "")] },
    scope = time,
    looks = looks.root,
  )

  private fun file(path: String, size: Int = 1, changedAt: Long = 1_000): Path {
    val file = root.resolve(path)
    Files.createDirectories(file.parent)
    Files.write(file, ByteArray(size))
    return Files.setLastModifiedTime(file, FileTime.fromMillis(changedAt))
  }

  private fun names(wish: FolderWish = FolderWish(PLACE, "")) = runBlocking { explorer().list(wish).items.map(Entry::name) }

  private fun troubleOf(work: suspend Explorer.() -> Unit): Trouble =
    assertThrows(ExplorerException::class.java) { runBlocking { explorer().work() } }.trouble

  @Test
  fun `shows folders first and counts as people do`() {
    listOf("10.jpg", "2.jpg", "B.txt", "a.txt", "zoo/x", "Album/x").forEach(::file)
    assertEquals(listOf("Album", "zoo", "2.jpg", "10.jpg", "a.txt", "B.txt"), names())
    assertEquals(
      listOf("zoo", "Album", "B.txt", "a.txt", "10.jpg", "2.jpg"),
      names(FolderWish(PLACE, "", isDescending = true)),
    )
  }

  @Test
  fun `sorts by size, time and kind`() {
    file("a.txt", size = 3, changedAt = 1_000)
    file("b.jpg", size = 1, changedAt = 3_000)
    file("c.jpg", size = 2, changedAt = 2_000)
    assertEquals(listOf("b.jpg", "c.jpg", "a.txt"), names(FolderWish(PLACE, "", SortBy.SIZE)))
    assertEquals(listOf("a.txt", "c.jpg", "b.jpg"), names(FolderWish(PLACE, "", SortBy.CHANGED)))
    assertEquals(listOf("b.jpg", "c.jpg", "a.txt"), names(FolderWish(PLACE, "", SortBy.KIND)))
  }

  @Test
  fun `hides what begins with a dot until it is wished`() {
    listOf(".nomedia", "a.txt").forEach(::file)
    assertEquals(listOf("a.txt"), names())
    assertEquals(listOf(".nomedia", "a.txt"), names(FolderWish(PLACE, "", withHidden = true)))
  }

  @Test
  fun `finds names with every word in any order`() {
    listOf("Garden plan.txt", "plan of the garden.txt", "plan.txt", ".garden plan.txt").forEach(::file)
    assertEquals(listOf("Garden plan.txt", "plan of the garden.txt"), names(FolderWish(PLACE, "", search = " GARDEN plan ")))
  }

  @Test
  fun `keeps the data of the app closed, also behind a link and in other letters`() {
    file("Android/data/own/key.txt")
    file("Android/data/other/a.txt")
    Files.createSymbolicLink(root.resolve("link"), root.resolve("Android/data/own"))
    val own = object : Places {
      override fun all() = listOf(Place(PLACE, PlaceKind.STORAGE, root))

      override fun closed() = listOf(root.resolve("Android/data/own"))
    }
    val explorer = Explorer(own, ::asPeopleCount, { null }, time, looks.root)
    assertEquals(listOf("other"), runBlocking { explorer.list(FolderWish(PLACE, "Android/data")) }.items.map(Entry::name))
    for (path in listOf("Android/data/own", "Android/data/own/key.txt", "Android/data/own/away", "Android/data/OWN", "link/key.txt")) {
      val refusal = assertThrows(ExplorerException::class.java) { runBlocking { explorer.look(PLACE, path) } }
      assertEquals(path, Trouble.DENIED, refusal.trouble)
    }
    assertEquals("a.txt", runBlocking { explorer.look(PLACE, "Android/data/other/a.txt") }.entry.name)
  }

  @Test
  fun `gives an entry in the words of the contract`() {
    file("a.jpg", size = 5, changedAt = 1_000)
    val entry = runBlocking { explorer().list(FolderWish(PLACE, "")).toMap() }
    val expected = mapOf(
      "name" to "a.jpg",
      "kind" to "file",
      "sizeBytes" to 5L,
      "changedAt" to "1970-01-01T00:00:01Z",
      "hasThumbnail" to true,
    )
    assertEquals(mapOf("items" to listOf(expected), "total" to 1, "canWrite" to true), entry)
  }

  @Test
  fun `tells where a link leads`() {
    file("real/x")
    Files.createSymbolicLink(root.resolve("folder"), root.resolve("real"))
    Files.createSymbolicLink(root.resolve("file"), root.resolve("real/x"))
    Files.createSymbolicLink(root.resolve("nothing"), root.resolve("away"))
    val ends = runBlocking { explorer().list(FolderWish(PLACE, "")).items }.associate { it.name to it.leadsTo }
    assertEquals(mapOf("folder" to LinkEnd.FOLDER, "real" to null, "file" to LinkEnd.FILE, "nothing" to LinkEnd.NOTHING), ends)
    val details = runBlocking { explorer().look(PLACE, "folder") }
    assertEquals(root.resolve("real").toString(), details.target)
    assertEquals(EntryKind.LINK, details.entry.kind)
  }

  @Test
  fun `gives a long folder in pages that stay the same`() = runBlocking {
    repeat(5) { file("$it.txt") }
    val explorer = explorer()
    val first = explorer.list(FolderWish(PLACE, "", limit = 2))
    file("00.txt")
    val second = explorer.list(FolderWish(PLACE, "", limit = 2, cursor = first.nextCursor))
    val third = explorer.list(FolderWish(PLACE, "", limit = 2, cursor = second.nextCursor))
    assertEquals(List(5) { "$it.txt" }, (first.items + second.items + third.items).map(Entry::name))
    assertEquals(5, first.total)
    assertNull(third.nextCursor)
  }

  @Test
  fun `forgets the pages after two minutes`() {
    repeat(3) { file("$it.txt") }
    val explorer = explorer()
    val cursor = runBlocking { explorer.list(FolderWish(PLACE, "", limit = 1)) }.nextCursor
    val next = FolderWish(PLACE, "", limit = 1, cursor = cursor)
    time.advanceTimeBy(1.minutes)
    assertEquals(listOf("1.txt"), runBlocking { explorer.list(next) }.items.map(Entry::name))
    time.advanceTimeBy(2.minutes)
    val refusal = assertThrows(ExplorerException::class.java) { runBlocking { explorer.list(next) } }
    assertEquals(Trouble.STALE, refusal.trouble)
  }

  @Test
  fun `looks at the right before each page`() {
    listOf("a.txt", "b.txt", "Trip/a.txt").forEach(::file)
    val explorer = explorer()
    val cursor = runBlocking { explorer.list(FolderWish(PLACE, "", limit = 1)) }.nextCursor
    fun refusal(path: String) = assertThrows(ExplorerException::class.java) {
      runBlocking { explorer.list(FolderWish(PLACE, path, cursor = cursor)) }
    }.trouble
    assertEquals(Trouble.STALE, refusal("Trip"))
    state = PlaceState.NEEDS_RIGHT
    assertEquals(Trouble.DENIED, refusal(""))
    state = PlaceState.READY
    assertEquals(2, runBlocking { explorer.list(FolderWish(PLACE, "", cursor = cursor)) }.items.size)
  }

  @Test
  fun `says why it cannot show something`() {
    file("a.txt")
    assertEquals(Trouble.MISSING, troubleOf { list(FolderWish(PLACE, "away")) })
    assertEquals(Trouble.UNSUPPORTED, troubleOf { list(FolderWish(PLACE, "a.txt")) })
    assertEquals(Trouble.GONE, troubleOf { list(FolderWish("card:1A2B-3C4D", "")) })
    assertEquals(Trouble.STALE, troubleOf { list(FolderWish(PLACE, "", cursor = "nonsense")) })
    for (path in listOf("..", "a/../b", "/a", "a/", "a//b", ".", "a\u0000b", "caf‛E9", "x".repeat(5_000))) {
      assertEquals(path, Trouble.BAD_NAME, troubleOf { look(PLACE, path) })
    }
    state = PlaceState.NEEDS_RIGHT
    assertEquals(Trouble.DENIED, troubleOf { list(FolderWish(PLACE, "")) })
  }

  @Test
  fun `says that a card is gone, and not that a file is missing`() {
    val card = Explorer({ listOf(Place("card", PlaceKind.CARD, root.resolve("out"))) }, ::asPeopleCount, { null }, time, looks.root)
    val refusal = assertThrows(ExplorerException::class.java) { runBlocking { card.look("card", "a.txt") } }
    assertEquals(Trouble.GONE, refusal.trouble)
  }

  @Test
  fun `opens a name with the mark of the contract in it`() {
    file("odd‛name.txt")
    val shown = runBlocking { explorer().list(FolderWish(PLACE, "")).toMap()["items"] as List<*> }.first() as Map<*, *>
    assertEquals("odd‛‛name.txt", shown["name"])
    assertEquals("odd‛name.txt", runBlocking { explorer().look(PLACE, "odd‛‛name.txt") }.entry.name)
  }

  @Test
  fun `promises a picture only for a file that can have one`() {
    file("empty.jpg", size = 0)
    file("a.jpg")
    file("a.txt")
    val entries = runBlocking { explorer().list(FolderWish(PLACE, "")).items }.associateBy(Entry::name)
    assertTrue(entries.getValue("a.jpg").hasThumbnail)
    assertFalse(entries.getValue("empty.jpg").hasThumbnail)
    assertFalse(entries.getValue("a.txt").hasThumbnail)
  }
}
