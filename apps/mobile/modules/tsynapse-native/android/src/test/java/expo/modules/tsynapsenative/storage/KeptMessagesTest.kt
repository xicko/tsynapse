package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.goBackTo
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File

private const val DAY = 24 * 60 * 60 * 1000L

@RunWith(RobolectricTestRunner::class)
class KeptMessagesTest {
  private var now = 100 * DAY
  private val database = ServiceDatabase(context)
  private val kept = KeptMessages(database, now = { now })

  @After
  fun close() = database.close()

  private fun keep(key: String, id: String = "1", endsAt: Long? = null, sessionId: String? = null) =
    kept.keep(KeptMessage(key, id, sentAt = now, shownAt = now, endsAt = endsAt, sessionId = sessionId, content = "text of $key"))

  private fun keys() = kept.all().map { it.key }

  private fun rows() = database.readableDatabase.rawQuery("SELECT count(*) FROM kept_messages", null).use {
    it.moveToFirst()
    it.getInt(0)
  }

  @Test
  fun `keeps the newest 200, and one of each key`() {
    keep("first")
    repeat(300) { keep("the same", id = "$it") }
    assertEquals(listOf("first", "the same"), keys())
    repeat(250) { keep("note:$it") }
    assertEquals(MOST_KEPT, rows())
    assertEquals("note:50" to "note:249", keys().first() to keys().last())
  }

  @Test
  fun `a text leaves after 7 days or with its end, also when nothing new comes`() {
    keep("old")
    now += 3 * DAY
    keep("request", endsAt = now + 1_000)
    keep("note")
    now += 1_000
    assertEquals(listOf("old", "note"), keys())
    now += 4 * DAY
    assertEquals(listOf("note"), keys())
    assertEquals(3, rows())
    kept.dropOld()
    assertEquals(1, rows())
  }

  @Test
  fun `forgets only the message that is meant`() {
    keep("note", id = "newer")
    kept.forget("note", "older")
    kept.forgetSentUntil(mapOf("note" to now - 1))
    assertEquals(listOf("note"), keys())
    kept.forgetSentUntil(mapOf("note" to now))
    assertEquals(emptyList<String>(), keys())

    keep("approval", sessionId = "a")
    keep("outcome", sessionId = "a")
    keep("other", sessionId = "b")
    kept.forgetSession("a")
    assertEquals(listOf("other"), keys())
  }

  @Test
  fun `another hub finds nothing`() {
    val settings = ServiceSettings(database)
    settings.useHub("http://hub.test:7420")
    keep("note")
    settings.useHub("http://hub.test:7420")
    assertEquals(1, rows())
    settings.useHub("http://other.test:7420")
    assertEquals(0, rows())
  }

  @Test
  fun `no file has a text any more once all are forgotten`() {
    val filesWithTheText = {
      context.noBackupFilesDir.walk().filter { it.isFile && "text of note" in it.readText(Charsets.ISO_8859_1) }.toList()
    }
    keep("note")
    assertTrue(filesWithTheText().isNotEmpty())
    kept.forgetAll()
    assertEquals(emptyList<File>(), filesWithTheText())
  }

  @Test
  fun `works after an update from a version that did not keep them`() {
    keep("note")
    database.goBackTo(version = 5) { it.execSQL("DROP TABLE kept_messages") }
    ServiceDatabase(context).use { updated ->
      val again = KeptMessages(updated, now = { now })
      assertEquals(0, again.all().size)
      again.keep(KeptMessage("note", "1", now, now, null, null, "text"))
      assertEquals(1, again.all().size)
    }
  }
}
