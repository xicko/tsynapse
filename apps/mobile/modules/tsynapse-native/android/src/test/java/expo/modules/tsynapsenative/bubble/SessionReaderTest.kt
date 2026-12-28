package expo.modules.tsynapsenative.bubble

import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.testing.FakeSessions
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.OTHER_SESSION
import expo.modules.tsynapsenative.testing.REQUEST
import expo.modules.tsynapsenative.testing.SESSION
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class SessionReaderTest {
  private val fixture = Fixture()
  private val hub = FakeSessions(fixture.hub)
  private val api = SessionApi(TailnetGuard({ false }, { false }), fixture.settings::hubUrl, 500, 500)
  private val reader = SessionReader(api, SESSION)

  @After
  fun close() = fixture.close()

  private fun read() = runBlocking { reader.read() }

  private fun found() = read() as SessionReading.Found

  @Test
  fun `shows what was said and leaves out what the agent did`() {
    hub.says("prompt", "fix it").says("tool", "npm test").says("result", "x".repeat(5_000))
    hub.says("state", "working").says("message", "Done").says("error", "but").says("prompt", "go on", "automatic")
    assertEquals(
      listOf(LineKind.OWNER to "fix it", LineKind.AGENT to "Done", LineKind.PROBLEM to "but", LineKind.HUB to "go on"),
      found().lines.map { it.kind to it.text },
    )
  }

  @Test
  fun `reads further back only when little was said, and only what is new later`() {
    hub.says("prompt", "first").says("message", "second").says("message", "third")
    repeat(120) { hub.says("tool", "step $it") }
    assertEquals(listOf("first", "second", "third"), found().lines.map { it.text })
    val reads = { hub.asked("GET", "/events").map { it.path.substringAfter('?') } }
    assertEquals(listOf("after=73&limit=50", "after=0&limit=200"), reads())
    found()
    assertEquals("nothing changed", 2, reads().size)
    hub.says("message", "fourth")
    assertEquals(listOf("first", "second", "third", "fourth"), found().lines.map { it.text })
    assertEquals("after=123&limit=200", reads().last())
  }

  @Test
  fun `keeps the newest messages only and cuts a very long one`() {
    repeat(30) { hub.says("message", "message $it") }
    hub.says("message", "a".repeat(3_999) + "\uD83D\uDE00" + "b".repeat(100))
    val lines = found().lines
    assertEquals(12, lines.size)
    assertEquals("a".repeat(3_999) + "…", lines.last().text)
  }

  @Test
  fun `lists the requests of this session and asks for none while nothing waits`() {
    hub.says("prompt", "fix it")
    assertEquals(emptyList<PendingRequest>(), found().requests)
    assertTrue(hub.asked("GET", "/agent-approvals").isEmpty())
    hub.asks(id = "another", of = OTHER_SESSION)
    hub.asks()
    val request = found().requests.single()
    assertEquals(listOf(REQUEST, "permission", "Bash", "rm -rf build"), request.run { listOf(id, kind, tool, summary) })
  }

  @Test
  fun `knows a session that is gone from a hub that is away`() {
    hub.disturb = { TestHub.problem(403) }
    assertTrue(read() is SessionReading.Refused)
    hub.disturb = { TestHub.json("<html>") }
    assertEquals(SessionReading.Away, read())
    hub.disturb = { TestHub.silence() }
    assertEquals(SessionReading.Away, read())
    hub.disturb = { null }
    hub.isArchived = true
    assertEquals(SessionReading.Gone(isArchived = true), read())
    hub.gone += SESSION
    assertEquals(SessionReading.Gone(isArchived = false), read())
    fixture.hub.close()
    assertEquals(SessionReading.Away, read())
  }

  @Test
  fun `tells once how far it was read`() = runBlocking {
    hub.says("message", "one")
    val session = found().session
    reader.tellSeen(session)
    reader.tellSeen(session)
    assertEquals(listOf(1L), hub.asked("PUT", "/seen").map { it.json.getLong("sequence") })
  }
}
