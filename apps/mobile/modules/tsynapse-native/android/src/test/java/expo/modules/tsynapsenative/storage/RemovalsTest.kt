package expo.modules.tsynapsenative.storage

import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.goBackTo
import expo.modules.tsynapsenative.testing.titles
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

private const val HUB = "http://hub.test:7420"

@RunWith(RobolectricTestRunner::class)
class RemovalsTest {
  private var now = 1_767_323_045_678
  private val database = ServiceDatabase(context)
  private val settings = ServiceSettings(database)
  private val removals = Removals(database, { now })

  @After
  fun close() = database.close()

  private fun waiting(): List<String> {
    val found = mutableListOf<String>()
    while (true) {
      val batch = removals.next() ?: return found
      found += batch.items.map { "${batch.kind} ${it.key} ${it.messageId}".trim() }
      removals.settle(batch)
    }
  }

  @Test
  fun `keeps nothing without a hub`() {
    assertFalse(removals.add(RemovalKind.SHOWN, "a"))
    assertNull(removals.next())
  }

  @Test
  fun `gives each kind on its own and the last time of a key`() {
    settings.useHub(HUB)
    removals.add(RemovalKind.PUSHED, "note:1", "first")
    removals.add(RemovalKind.SHOWN, "a")
    now += 5
    removals.add(RemovalKind.SHOWN, "a")
    removals.add(RemovalKind.PUSHED, "note:1", "second")
    assertEquals(now, removals.next()?.items?.single()?.removedAt)
    assertEquals(HUB, removals.next()?.hubUrl)
    assertEquals(listOf("SHOWN a", "PUSHED note:1 second"), waiting())
  }

  @Test
  fun `keeps several at once, and none of them without a hub`() {
    val read = mapOf("note:1" to "first", "note:2" to "second")
    assertFalse(removals.addAll(RemovalKind.PUSHED, read))
    assertEquals(0, removals.size)
    settings.useHub(HUB)
    assertTrue(removals.addAll(RemovalKind.PUSHED, read))
    assertEquals(listOf("PUSHED note:1 first", "PUSHED note:2 second"), waiting())
  }

  @Test
  fun `what is removed again while the hub hears of it is told again`() {
    settings.useHub(HUB)
    removals.add(RemovalKind.SHOWN, "a")
    val told = checkNotNull(removals.next())
    removals.add(RemovalKind.SHOWN, "a")
    removals.settle(told)
    assertEquals(1, removals.size)
  }

  @Test
  fun `forgets the oldest when there are too many, and what is two weeks old`() {
    settings.useHub(HUB)
    repeat(520) { removals.add(RemovalKind.SHOWN, "key $it") }
    assertEquals("SHOWN key 20", waiting().also { assertEquals(500, it.size) }.first())
    removals.add(RemovalKind.SHOWN, "old")
    now += TimeUnit.DAYS.toMillis(15)
    removals.add(RemovalKind.SHOWN, "new")
    assertEquals(listOf("SHOWN new"), waiting())
  }

  @Test
  fun `another hub does not hear of it`() {
    settings.useHub(HUB)
    removals.add(RemovalKind.SHOWN, "a")
    settings.useHub("http://other.test:7420")
    assertEquals(0, removals.size)
  }

  @Test
  fun `an update from the version before keeps what was removed`() {
    settings.useHub(HUB)
    removals.add(RemovalKind.SHOWN, "a")
    database.goBackTo(version = 10)
    ServiceDatabase(context).use { updated ->
      val removed = Removals(updated, { now })
      removed.add(RemovalKind.SHOWN, "b", ending = Ending.OPENED)
      assertEquals(listOf("a" to "", "b" to "opened"), removed.next()?.items?.map { it.key to it.ending })
    }
  }

  @Test
  fun `an update keeps what waits and adds the table`() {
    settings.useHub(HUB)
    Outbox(database).add("waiting")
    database.goBackTo(version = 4)
    ServiceDatabase(context).use { updated ->
      assertEquals(listOf("waiting"), Outbox(updated).titles())
      assertTrue(Removals(updated).add(RemovalKind.SHOWN, "a"))
    }
  }
}
