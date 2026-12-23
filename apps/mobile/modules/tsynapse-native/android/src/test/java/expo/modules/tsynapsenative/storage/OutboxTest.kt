package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteException
import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.titles
import expo.modules.tsynapsenative.testing.waiting
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

private const val ONE_ROW = 300L

@RunWith(RobolectricTestRunner::class)
class OutboxTest {
  private var now = 1_000_000_000_000L
  private var capacity = 100 * ONE_ROW
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val outbox = Outbox(database, { now }, { capacity })

  @Before
  fun connect() {
    settings.useHub("http://hub.test:7420")
  }

  @After
  fun close() = database.close()

  private fun first() = checkNotNull(outbox.nextBatch(mostItems = 1)).items.single()

  @Test
  fun `hands over in order and knows how many remain`() {
    outbox.add("a", "b", "c")
    val batch = checkNotNull(outbox.nextBatch(mostItems = 2))
    assertEquals("http://hub.test:7420", batch.hubUrl)
    assertEquals(listOf("""{"title":"a"}""", """{"title":"b"}"""), batch.items.map { it.body })
    assertEquals(1, batch.remaining)
    assertTrue(outbox.settle(batch, batch.items.last().sequence))
    assertEquals(listOf("c"), outbox.titles())
    outbox.remove(first().sequence)
    assertNull(outbox.nextBatch(mostItems = 2))
  }

  @Test
  fun `a batch has a limit for its size, but holds at least one`() {
    outbox.add("a", "b", "c", "d")
    assertEquals(3, outbox.nextBatch(mostItems = 100, mostBytes = 700)?.items?.size)
    assertEquals(1, outbox.nextBatch(mostItems = 100, mostBytes = 1)?.items?.size)
  }

  @Test
  fun `a loud app loses its own oldest and nobody else's`() {
    outbox.add(waiting("payment", app = "bank"))
    outbox.add(waiting("parcel", app = "mail"))
    repeat(500) {
      now += 1_000
      outbox.add(waiting("$it", app = "loud"))
    }
    val kept = outbox.titles()
    assertEquals(listOf("payment", "parcel"), kept.take(2))
    assertEquals("499", kept.last())
    val leftOut = outbox.leftOut.single()
    assertEquals("loud", leftOut.appId)
    assertEquals(502 - kept.size, leftOut.count)
    assertEquals(1_000_000_001_000, leftOut.firstAt)
    assertEquals(1_000_000_000_000 + leftOut.count * 1_000, leftOut.lastAt)
  }

  @Test
  fun `keeps far more than a day of notifications`() {
    val roomy = Outbox(database, { now })
    database.writableDatabase.beginTransaction()
    repeat(2_000) {
      now += TimeUnit.MINUTES.toMillis(5)
      roomy.add(waiting("$it"))
    }
    database.writableDatabase.setTransactionSuccessful()
    database.writableDatabase.endTransaction()
    assertEquals(2_000, roomy.size)
    assertTrue(roomy.leftOut.isEmpty())
  }

  @Test
  fun `makes room when the phone has little space left`() {
    outbox.add("a", "b", "c", "d", "e")
    capacity = 2 * ONE_ROW
    outbox.add("f")
    assertEquals(listOf("e", "f"), outbox.titles())
    assertEquals(4, outbox.leftOut.single().count)
  }

  @Test
  fun `drops and counts what waited too long`() {
    outbox.add("old")
    now += TimeUnit.DAYS.toMillis(14)
    outbox.add("new")
    assertEquals(listOf("old", "new"), outbox.titles())
    now += 1
    assertEquals(1, outbox.size)
    outbox.dropExpired()
    database.readableDatabase.rawQuery("SELECT body FROM waiting", null).use { assertEquals(1, it.count) }
    assertEquals(LeftOut("org.example.chat", 1, 1_000_000_000_000, 1_000_000_000_000), outbox.leftOut.single())
  }

  @Test
  fun `survives a restart with its numbers and its counts`() {
    outbox.add("a", "b", "c")
    outbox.moveBack(first().sequence)
    outbox.leaveOut(first().sequence)
    val before = outbox.nextBatch(mostItems = 100)
    database.close()

    ServiceDatabase(context).use { reopened ->
      val restarted = Outbox(reopened, { now })
      assertEquals(before, restarted.nextBatch(mostItems = 100))
      assertEquals(listOf("c", "a"), restarted.titles())
      assertEquals(1, restarted.leftOut.single().count)
    }
  }

  @Test
  fun `a number is never given twice`() {
    outbox.add("a")
    val sequence = first().sequence
    outbox.remove(sequence)
    outbox.add("b")
    assertTrue(first().sequence > sequence)
  }

  @Test
  fun `a hub that knows later numbers gets a new queue`() {
    outbox.add("a")
    val batch = checkNotNull(outbox.nextBatch(mostItems = 100))
    assertFalse(outbox.settle(batch, batch.items.last().sequence + 1))
    val again = checkNotNull(outbox.nextBatch(mostItems = 100))
    assertNotEquals(batch.queueId, again.queueId)
    assertEquals(batch.items, again.items)
    assertTrue(outbox.settle(batch, batch.items.last().sequence))
    assertEquals(1, outbox.size)
  }

  @Test
  fun `remembers which ones the owner has already dismissed`() {
    outbox.add(waiting("a", key = "one"))
    outbox.add(waiting("b", key = "two"))
    outbox.dismiss("one")
    assertEquals(listOf(true, false), outbox.nextBatch(mostItems = 100)?.items?.map { it.isDismissed })
  }

  @Test
  fun `stores nothing before there is a hub`() {
    database.writableDatabase.delete("settings", null, null)
    assertFalse(outbox.add(waiting("a")))
    assertEquals(0, outbox.size)
  }

  @Test
  fun `keeps every notification that arrives at the same time`() {
    capacity = 200 * ONE_ROW
    val threads = (1..8).map { number -> thread { repeat(20) { outbox.add("$number-$it") } } }
    threads.forEach { it.join() }
    assertEquals(160, outbox.titles().toSet().size)
  }

  @Test
  fun `a full disk loses nothing that is stored`() {
    capacity = Long.MAX_VALUE
    outbox.add("a")
    val before = database.writableDatabase.maximumSize
    database.writableDatabase.transaction { maximumSize = 1 }
    assertThrows(SQLiteException::class.java) {
      repeat(1_000) { outbox.add(waiting("b".repeat(1_000))) }
    }
    assertTrue(outbox.titles().first() == "a")
    database.writableDatabase.transaction { maximumSize = before }
    outbox.add("c")
    assertEquals("c", outbox.titles().last())
  }

  @Test
  fun `is stored where backups do not look`() {
    outbox.add("private")
    val stored = File(database.writableDatabase.path)
    assertEquals(context.noBackupFilesDir.canonicalFile, stored.canonicalFile.parentFile)
  }

  @Test
  fun `an update keeps the hub, the settings and what waits`() {
    settings.rememberAdbPort(5555)
    database.close()
    val file = File(context.noBackupFilesDir, "tsynapse-services.db")
    SQLiteDatabase.openDatabase(file.path, null, 0).use { old ->
      for (table in listOf("waiting", "dropped", "shown", "seen_messages")) old.execSQL("DROP TABLE $table")
      old.execSQL(
        "CREATE TABLE waiting (id INTEGER PRIMARY KEY AUTOINCREMENT, body TEXT NOT NULL, " +
          "stored_at INTEGER NOT NULL, failures INTEGER NOT NULL DEFAULT 0)"
      )
      for ((body, failures) in listOf("""{"appId":"bank","title":"a"}""" to 1, "not json" to 0)) {
        val row = ContentValues().apply {
          put("body", body)
          put("stored_at", now)
          put("failures", failures)
        }
        old.insertOrThrow("waiting", null, row)
      }
      old.version = 1
    }

    ServiceDatabase(context).use { updated ->
      val restarted = ServiceSettings(updated)
      assertEquals("http://hub.test:7420", restarted.hubUrl)
      assertEquals(5555, restarted.adbPort)
      val batch = checkNotNull(Outbox(updated, { now }).nextBatch(mostItems = 100))
      assertEquals(listOf("not json", """{"appId":"bank","title":"a"}"""), batch.items.map { it.body })
    }
  }

  @Test
  fun `an older app keeps the hub and starts an empty queue`() {
    outbox.add("a")
    database.writableDatabase.version = 99
    database.close()
    ServiceDatabase(context).use { older ->
      assertEquals("http://hub.test:7420", ServiceSettings(older).hubUrl)
      assertEquals(0, Outbox(older, { now }).size)
    }
  }
}
