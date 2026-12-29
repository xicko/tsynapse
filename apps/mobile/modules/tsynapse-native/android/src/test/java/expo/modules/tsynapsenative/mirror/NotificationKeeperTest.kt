package expo.modules.tsynapsenative.mirror

import android.service.notification.StatusBarNotification
import androidx.core.app.NotificationCompat.MessagingStyle
import androidx.core.app.Person
import expo.modules.tsynapsenative.storage.Ending
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.ShownNotifications
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.posted
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

private const val HUB = "http://hub.test:7420"
private const val NOON = 1_767_323_045_678

private val owner = Person.Builder().setName("Me").build()
private val ana = Person.Builder().setName("Ana").build()
private val ben = Person.Builder().setName("Ben").build()

private class Sent(val text: String, val at: Long, val by: Person? = ana)

@RunWith(RobolectricTestRunner::class)
class NotificationKeeperTest {
  private var now = NOON
  private var database = ServiceDatabase(context)
  private var outbox = Outbox(database, { now })
  private var keeper = NotificationKeeper(ShownNotifications(database), outbox, Removals(database)) { now }
  private val reader = NotificationReader(context.packageManager)

  @Before
  fun connect() {
    ServiceSettings(database).useHub(HUB)
  }

  @After
  fun close() = database.close()

  private fun restart() {
    database.close()
    database = ServiceDatabase(context)
    outbox = Outbox(database, { now })
    keeper = NotificationKeeper(ShownNotifications(database), outbox, Removals(database)) { now }
  }

  private fun seen(posted: StatusBarNotification) = SeenNotification(posted, checkNotNull(reader.read(posted)))

  private fun keep(posted: StatusBarNotification) = keeper.keep(seen(posted))

  private fun catchUp(vararg active: StatusBarNotification) = keeper.catchUp(active.map { seen(it) })

  private fun chat(vararg messages: Sent, group: String? = null, id: Int = 1) = posted(id = id, postTime = now) {
    val style = MessagingStyle(owner).setConversationTitle(group).setGroupConversation(group != null)
    for (message in messages) style.addMessage(message.text, message.at, message.by)
    setStyle(style)
  }

  private fun kept(field: String = "body"): List<String> =
    outbox.nextBatch(mostItems = 1_000)?.items.orEmpty().map { JSONObject(it.body).optString(field) }

  @Test
  fun `each message of a conversation is its own entry with its sender and time`() {
    now = NOON + TimeUnit.HOURS.toMillis(8)
    keeper.catchUp(emptyList())
    now += TimeUnit.HOURS.toMillis(8)
    val messages = (1..9).map { Sent("message $it", now - it * -1_000 - 60_000, if (it % 2 == 0) ana else ben) }
    assertTrue(keep(chat(*messages.toTypedArray(), group = "Friends")))
    assertEquals((1..9).map { "message $it" }, kept())
    assertEquals(listOf("Friends: Ben", "Friends: Ana"), kept("title").take(2))
    assertEquals("Friends", kept("conversation").first())
    assertEquals(9, kept("postedAt").toSet().size)
    assertTrue(outbox.nextBatch(mostItems = 1)?.items?.single()?.isMessage == true)
  }

  @Test
  fun `a phone that was offline for hours gets the old messages, too`() {
    keeper.catchUp(emptyList())
    now += TimeUnit.HOURS.toMillis(9)
    keep(chat(Sent("morning", NOON + 60_000), Sent("evening", now - 1_000)))
    assertEquals(listOf("morning", "evening"), kept())
  }

  @Test
  fun `sends only what was added, also after a restart and under another key`() {
    val first = Sent("one", NOON - 3_000)
    val second = Sent("two", NOON - 2_000)
    keep(chat(first))
    keep(chat(first, second))
    keep(chat(first, second))
    restart()
    assertFalse(keep(chat(first, second)))
    keep(chat(first, second, Sent("three", NOON - 1_000), id = 7))
    assertEquals(listOf("one", "two", "three"), kept())
  }

  @Test
  fun `two messages with the same text or the same time are two`() {
    keep(chat(Sent("ok", NOON - 2_000), Sent("ok", NOON - 1_000), Sent("yes", NOON - 1_000)))
    keep(chat(Sent("yes", NOON - 1_000), Sent("yes", NOON - 1_000, ben)))
    assertEquals(listOf("ok", "ok", "yes", "yes"), kept())
  }

  @Test
  fun `the answers of the owner are not sent`() {
    val question = Sent("Lunch?", NOON - 3_000)
    keep(chat(question))
    keep(chat(question, Sent("Yes!", NOON - 2_000, null), Sent("When?", NOON - 1_000, owner)))
    keep(chat(question, Sent("Yes!", NOON - 2_000, null), Sent("Noon", NOON)))
    assertEquals(listOf("Lunch?", "Noon"), kept())
  }

  @Test
  fun `history from before mirroring began is not sent`() {
    keeper.catchUp(emptyList())
    now += 60_000
    keep(chat(Sent("last week", NOON - TimeUnit.DAYS.toMillis(7)), Sent("now", now)))
    assertEquals(listOf("now"), kept())
  }

  @Test
  fun `the first access sends nothing that is already shown`() {
    assertFalse(catchUp(posted(id = 1), chat(Sent("old", NOON), id = 2)))
    assertFalse(keep(posted(id = 1)))
    assertFalse(keep(chat(Sent("old", NOON), id = 2)))
    assertTrue(keep(chat(Sent("old", NOON), Sent("new", NOON + 1), id = 2)))
    assertEquals(listOf("new"), kept())
  }

  @Test
  fun `after a gap it sends what is still shown and new, once`() {
    catchUp()
    keep(posted(text = "known", id = 1, postTime = NOON + 1_000))
    now += TimeUnit.HOURS.toMillis(1)
    restart()
    val active = arrayOf(
      posted(text = "known", id = 1, postTime = NOON + 1_000),
      posted(text = "missed", id = 2, postTime = NOON + 2_000),
      posted(text = "missed too", id = 3, postTime = NOON + 3_000),
      posted(text = "from before", id = 4, postTime = NOON - 1_000),
    )
    assertTrue(catchUp(*active))
    assertFalse(catchUp(*active))
    assertEquals(listOf("known", "missed", "missed too"), kept())
    assertEquals(3, kept("postedAt").toSet().size)
  }

  @Test
  fun `another hub gets nothing that was shown before it was chosen`() {
    catchUp()
    now += 60_000
    ServiceSettings(database) { now }.useHub("http://other.test:7420")
    assertFalse(catchUp(posted(text = "for the old hub", postTime = NOON + 1_000)))
  }

  @Test
  fun `a clock that was set back does not silence the phone`() {
    catchUp()
    now -= TimeUnit.DAYS.toMillis(30)
    assertTrue(keep(chat(Sent("hello", now - 1_000))))
    assertTrue(catchUp(posted(text = "missed", postTime = now)))
  }

  @Test
  fun `says which waiting ones were dismissed on the phone`() {
    keep(posted(text = "read", id = 1))
    keep(posted(text = "timed out", id = 2))
    keeper.removed(posted(id = 1).key, ending = Ending.SWIPED)
    keeper.removed(posted(id = 2).key, ending = null)
    assertEquals(listOf(true, false), outbox.nextBatch(mostItems = 9)?.items?.map { it.isDismissed })
    assertTrue("it came back", keep(posted(text = "read", id = 1)))
  }

  @Test
  fun `the hub hears only of what was removed by the owner or the app`() {
    val removals = Removals(database)
    assertFalse(keeper.removed(posted(id = 1).key, ending = null))
    assertEquals(0, removals.size)
    keep(posted(id = 2))
    assertTrue(keeper.removed(posted(id = 2).key, ending = Ending.SWIPED))
    val told = removals.next()?.items?.single()
    assertEquals(outbox.nextBatch(mostItems = 1)?.items?.single()?.key, told?.key)
    assertEquals("swiped", told?.ending)
  }

  @Test
  fun `an update is told apart from news`() {
    fun delivery(text: String, isQuiet: Boolean) = posted(text = text) { setOnlyAlertOnce(isQuiet) }
    keep(delivery("6 stops away", isQuiet = true))
    keep(delivery("5 stops away", isQuiet = true))
    keep(posted(text = "Downloading") { setProgress(100, 40, false) })
    keep(delivery("At the door", isQuiet = false))
    keep(chat(Sent("Hi", NOON), id = 2))
    keep(chat(Sent("Hi", NOON), Sent("Hello?", NOON + 1), id = 2))
    val updates = outbox.nextBatch(mostItems = 9)?.items?.map { it.isUpdate }
    assertEquals(listOf(false, true, true, false, false, false), updates)
  }
}
