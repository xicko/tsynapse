package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

@RunWith(RobolectricTestRunner::class)
class OutboxTest {
  private var now = 1_000_000_000_000L
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val outbox = Outbox(database, { now }, capacity = 3, longestWait = TimeUnit.HOURS.toMillis(24))

  @Before
  fun connect() {
    settings.useHub("http://hub.test:7420")
  }

  @After
  fun close() = database.close()

  private fun Outbox.takeAll(): List<String> = generateSequence { next()?.also { remove(it.id) }?.body }.toList()

  @Test
  fun `keeps the order`() {
    listOf("a", "b", "c").forEach(outbox::add)
    assertEquals(listOf("a", "b", "c"), outbox.takeAll())
    assertNull(outbox.next())
  }

  @Test
  fun `drops the oldest when it is full`() {
    listOf("a", "b", "c", "d", "e").forEach(outbox::add)
    assertEquals(3, outbox.size)
    assertEquals(listOf("c", "d", "e"), outbox.takeAll())
  }

  @Test
  fun `drops what waited too long`() {
    outbox.add("old")
    now += TimeUnit.HOURS.toMillis(24)
    outbox.add("new")
    assertEquals("old", outbox.next()?.body)
    now += 1
    assertEquals(1, outbox.size)
    assertEquals(listOf("new"), outbox.takeAll())
  }

  @Test
  fun `deletes the text of what waited too long without being asked for the next one`() {
    outbox.add("old")
    now += TimeUnit.HOURS.toMillis(24) + 1
    outbox.dropExpired()
    database.readableDatabase.rawQuery("SELECT body FROM waiting", null).use { assertEquals(0, it.count) }
  }

  @Test
  fun `survives a restart`() {
    outbox.add("a")
    outbox.add("b")
    outbox.moveBack(checkNotNull(outbox.next()).id)
    database.close()

    ServiceDatabase(context).use { reopened ->
      val restarted = Outbox(reopened, { now })
      assertEquals("http://hub.test:7420", restarted.next()?.hubUrl)
      assertEquals(listOf("b", "a"), restarted.takeAll())
    }
  }

  @Test
  fun `belongs to one hub`() {
    outbox.add("for the first hub")
    assertFalse(settings.useHub("http://hub.test:7420"))
    assertEquals(1, outbox.size)
    assertTrue(settings.useHub("http://other.test:7420"))
    assertEquals(0, outbox.size)
    outbox.add("for the other hub")
    assertEquals("http://other.test:7420", outbox.next()?.hubUrl)
  }

  @Test
  fun `a late answer for a removed notification does not remove a newer one`() {
    outbox.add("first")
    val first = checkNotNull(outbox.next())
    settings.useHub("http://other.test:7420")
    outbox.add("second")
    assertNotEquals(first.id, outbox.next()?.id)
    outbox.remove(first.id)
    assertEquals("second", outbox.next()?.body)
  }

  @Test
  fun `stores nothing before there is a hub`() {
    database.writableDatabase.delete("settings", null, null)
    assertFalse(outbox.add("a"))
    assertEquals(0, outbox.size)
  }

  @Test
  fun `keeps every notification that arrives at the same time`() {
    val roomy = Outbox(database, { now }, capacity = 200)
    val threads = (1..8).map { number -> thread { repeat(20) { roomy.add("$number-$it") } } }
    threads.forEach { it.join() }
    assertEquals(160, roomy.takeAll().toSet().size)
  }

  @Test
  fun `is stored where backups do not look`() {
    outbox.add("private")
    val stored = File(database.writableDatabase.path)
    assertEquals(context.noBackupFilesDir.canonicalFile, stored.canonicalFile.parentFile)
  }
}
