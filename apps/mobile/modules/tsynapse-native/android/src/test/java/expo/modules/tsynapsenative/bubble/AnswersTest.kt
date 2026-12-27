package expo.modules.tsynapsenative.bubble

import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.chat.ChatApi
import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.OTHER_SESSION
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Deferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

private const val DAY = 24 * 60 * 60 * 1000L
private const val PATIENCE = 2_000L

@RunWith(RobolectricTestRunner::class)
class AnswersTest {
  private val fixture = Fixture()
  private val hub = FakeSessions(fixture.hub)
  private var now = 1_767_323_045_678
  private val guard = TailnetGuard({ false }, { false })
  private val api = SessionApi(guard, fixture.settings::hubUrl, 500, 500)
  private val chats = ChatApi(HubCalls(guard, fixture.settings::hubUrl, 500))
  private val place = AnswerPlace(SESSION)

  private fun start() = Answers(fixture.settings, api, chats, CoroutineScope(SupervisorJob() + Dispatchers.Default)) { now }

  private fun Answers.type(text: String, place: AnswerPlace = this@AnswersTest.place) = runBlocking {
    write(place, text)
    saved()
  }

  private fun whileTheDiskIsBusy(work: () -> Unit) {
    val isBusy = CountDownLatch(1)
    val isDone = CountDownLatch(1)
    val other = thread {
      fixture.database.writableDatabase.transaction {
        isBusy.countDown()
        isDone.await(PATIENCE, TimeUnit.MILLISECONDS)
      }
    }
    try {
      isBusy.await()
      work()
      assertTrue("it waited for the disk", other.isAlive)
    } finally {
      isDone.countDown()
      other.join()
    }
  }

  private fun Answers.sendNow(place: AnswerPlace = this@AnswersTest.place) = runBlocking { send(place)?.await() }

  @After
  fun close() = fixture.close()

  @Test
  fun `what was typed is still there after the app was closed`() {
    start().type("run it again")
    assertEquals("run it again", start().draft(place))
    assertEquals("", start().draft(AnswerPlace(OTHER_SESSION)))
    assertEquals("", start().draft(AnswerPlace(SESSION, isInShade = true)))
    start().type("  ")
    assertEquals("", start().draft(place))
  }

  @Test
  fun `an answer goes out once and its text is gone`() {
    val answers = start()
    answers.write(place, " yes, go on \n")
    assertEquals(AnswerStep.SENT, answers.sendNow()?.step)
    assertEquals(listOf("yes, go on"), hub.answers)
    assertEquals("", answers.draft(place))
    assertNull("there is nothing more to send", answers.sendNow())
    answers.write(place, "yes, go on")
    answers.sendNow()
    assertEquals("the same words can be meant twice", 2, hub.answers.size)
  }

  @Test
  fun `an answer whose reply got lost is not said twice, also after a restart`() {
    hub.losesReplies = true
    val answers = start()
    answers.write(place, "delete the branch")
    assertEquals(AnswerStep.UNKNOWN, answers.sendNow()?.step)
    assertEquals("delete the branch", answers.draft(place))
    hub.losesReplies = false
    val restarted = start()
    assertEquals(AnswerStep.SENT, restarted.sendNow()?.step)
    assertEquals(listOf("delete the branch"), hub.answers)
    assertEquals(1, hub.asked("POST", "/messages").map { it.idempotencyKey }.toSet().size)
  }

  @Test
  fun `another text is another answer`() {
    hub.disturb = { if (it.path.endsWith("/messages")) TestHub.problem(503) else null }
    val answers = start()
    answers.write(place, "one")
    assertEquals(AnswerStep.REFUSED, answers.sendNow()?.step)
    hub.disturb = { null }
    answers.write(place, "two")
    assertEquals(AnswerStep.SENT, answers.sendNow()?.step)
    assertEquals(2, hub.asked("POST", "/messages").map { it.idempotencyKey }.toSet().size)
  }

  @Test
  fun `two presses are one answer`() {
    val answers = start()
    answers.write(place, "once")
    val first = checkNotNull(answers.send(place))
    assertNull(answers.send(place))
    runBlocking { first.await() }
    assertEquals(listOf("once"), hub.answers)
  }

  @Test
  fun `text that changed while the answer was on its way stays`() {
    val answers = start()
    answers.write(place, "first")
    val sending = checkNotNull(answers.send(place))
    answers.write(place, "first and more")
    runBlocking { sending.await() }
    assertEquals("first and more", answers.draft(place))
  }

  @Test
  fun `the app takes only the answer that it was told about, and none that is on its way`() {
    val inShade = AnswerPlace(SESSION, isInShade = true)
    val answers = start()
    answers.write(inShade, "first")
    val told = answers.unsentInShade().single()
    answers.write(inShade, "second")
    assertFalse(answers.take(told.name, told.text))
    val sending = checkNotNull(answers.send(inShade))
    assertTrue(answers.unsentInShade().isEmpty())
    assertFalse(answers.take(inShade.name, "second"))
    runBlocking { sending.await() }
    assertEquals(listOf("second"), hub.answers)
    answers.write(inShade, "third")
    assertTrue(answers.take(inShade.name, "third"))
    assertEquals("", answers.draft(inShade))
  }

  @Test
  fun `an answer that fails on its way is kept beside the next one, and one that arrives is not`() {
    val inShade = AnswerPlace(SESSION, isInShade = true)
    for ((fails, left) in listOf(true to setOf("first", "second"), false to setOf("second"))) {
      hub.disturb = { if (fails && it.path.endsWith("/messages")) TestHub.problem(503) else null }
      val answers = start()
      answers.write(inShade, "first")
      val sending = checkNotNull(answers.send(inShade))
      answers.writeAnother(inShade, "second")
      assertTrue("both wait until the first one ended", answers.unsentInShade().isEmpty())
      runBlocking { sending.await() }
      val unsent = answers.unsentInShade()
      assertEquals(left, unsent.map { it.text }.toSet())
      assertEquals("second", answers.draft(inShade))
      unsent.forEach { assertTrue(answers.take(it.name, it.text)) }
    }
  }

  @Test
  fun `says that an answer waits for a computer that is off`() {
    hub.isQueued = true
    val answers = start()
    answers.write(place, "later")
    assertEquals(AnswerStep.WAITS_FOR_COMPUTER, answers.sendNow()?.step)
    assertEquals("", answers.draft(place))
  }

  @Test
  fun `typing and sending do not wait for the disk, and nothing goes out before its key is stored`() {
    val storedKeys = mutableListOf<String?>()
    hub.disturb = {
      if (it.path.endsWith("/messages")) storedKeys += DraftStore(fixture.settings).read().byPlace[place.name]?.key
      null
    }
    val answers = start()
    answers.type("stop")
    var sending: Deferred<AnswerState>? = null
    whileTheDiskIsBusy {
      answers.write(place, "stop the")
      answers.write(place, "stop the tests")
      sending = answers.send(place)
      assertEquals("stop the tests", answers.draft(place))
      assertEquals(AnswerStep.SENDING, answers.states.value[place]?.step)
    }
    assertEquals(AnswerStep.SENT, runBlocking { checkNotNull(sending).await() }.step)
    assertEquals(listOf("stop the tests"), hub.answers)
    assertEquals(hub.asked("POST", "/messages").map { it.idempotencyKey }, storedKeys)
    assertEquals("", start().draft(place))
  }

  @Test
  fun `the last of many quick changes is the one that stays`() {
    val answers = start()
    repeat(200) { answers.write(place, "word $it") }
    runBlocking { answers.saved() }
    assertEquals("word 199", start().draft(place))
  }

  @Test
  fun `old drafts, drafts of deleted sessions and those of another hub go`() {
    start().type("old")
    now += 31 * DAY
    assertEquals("", start().draft(place))
    start().type("new")
    start().type("other", AnswerPlace(OTHER_SESSION))
    val answers = start()
    answers.forget(SESSION)
    runBlocking { answers.saved() }
    assertEquals("", start().draft(place))
    assertEquals("other", start().draft(AnswerPlace(OTHER_SESSION)))
    fixture.settings.useHub("http://other.test")
    answers.hubChanged()
    assertEquals("", answers.draft(AnswerPlace(OTHER_SESSION)))
    assertEquals("", start().draft(AnswerPlace(OTHER_SESSION)))
  }
}
