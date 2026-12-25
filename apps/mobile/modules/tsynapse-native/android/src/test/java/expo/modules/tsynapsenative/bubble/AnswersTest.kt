package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.OTHER_SESSION
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

private const val DAY = 24 * 60 * 60 * 1000L

@RunWith(RobolectricTestRunner::class)
class AnswersTest {
  private val fixture = Fixture()
  private val hub = FakeSessions(fixture.hub)
  private var now = 1_767_323_045_678
  private val api = SessionApi(TailnetGuard({ false }, { false }), fixture.settings::hubUrl, 500, 500)
  private val place = AnswerPlace(SESSION)

  private fun start() = Answers(fixture.settings, api, CoroutineScope(SupervisorJob() + Dispatchers.Default)) { now }

  private fun Answers.sendNow(place: AnswerPlace = this@AnswersTest.place) = runBlocking { send(place)?.await() }

  @After
  fun close() = fixture.close()

  @Test
  fun `what was typed is still there after the app was closed`() {
    start().write(place, "run it again")
    assertEquals("run it again", start().draft(place))
    assertEquals("", start().draft(AnswerPlace(OTHER_SESSION)))
    assertEquals("", start().draft(AnswerPlace(SESSION, isInShade = true)))
    start().write(place, "  ")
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
  fun `says that an answer waits for a computer that is off`() {
    hub.isQueued = true
    val answers = start()
    answers.write(place, "later")
    assertEquals(AnswerStep.WAITS_FOR_COMPUTER, answers.sendNow()?.step)
    assertEquals("", answers.draft(place))
  }

  @Test
  fun `old drafts, drafts of deleted sessions and those of another hub go`() {
    start().write(place, "old")
    now += 31 * DAY
    assertEquals("", start().draft(place))
    start().write(place, "new")
    start().write(AnswerPlace(OTHER_SESSION), "other")
    start().forget(SESSION)
    assertEquals("", start().draft(place))
    assertEquals("other", start().draft(AnswerPlace(OTHER_SESSION)))
    fixture.settings.useHub("http://other.test")
    assertEquals("", start().draft(AnswerPlace(OTHER_SESSION)))
  }
}
