package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class DeliveryTest {
  private val fixture = Fixture()
  private val hub = fixture.hub
  private val outbox = fixture.outbox
  private val delivery = Delivery(outbox, fixture.link)

  @After
  fun close() = fixture.close()

  private fun wait(vararg names: String) = names.forEach { outbox.add("""{"title":"$it"}""") }

  private fun deliver() = runBlocking { delivery.deliverAll() }

  private fun titles() = hub.mirrored.map { it.json.getString("title") }

  @Test
  fun `sends what waits in order`() {
    wait("a", "b", "c")
    assertTrue(deliver())
    assertEquals(listOf("a", "b", "c"), titles())
    assertEquals(0, outbox.size)
  }

  @Test
  fun `has nothing to do when nothing waits`() {
    assertTrue(deliver())
    assertTrue(hub.requests.isEmpty())
  }

  @Test
  fun `keeps everything while the hub cannot be reached`() {
    wait("a", "b")
    hub.respond = { TestHub.problem(503) }
    assertFalse(deliver())
    assertEquals(2, outbox.size)
    hub.respond = { null }
    assertTrue(deliver())
    assertEquals(listOf("a", "b"), titles())
  }

  @Test
  fun `keeps what may be accepted later`() {
    wait("a")
    for (status in listOf(401, 403, 404, 408, 421, 425, 429, 502, 503)) {
      hub.respond = { if (it.path.endsWith("/me")) null else TestHub.problem(status) }
      assertFalse("$status", deliver())
      assertEquals("$status", 1, outbox.size)
    }
  }

  @Test
  fun `drops what the hub will never accept and goes on`() {
    wait("bad", "good")
    hub.respond = { if (it.body.contains("bad")) TestHub.problem(422) else null }
    assertTrue(deliver())
    assertEquals(listOf("bad", "good"), titles())
    assertEquals(0, outbox.size)
  }

  @Test
  fun `one notification that breaks the hub does not block the others`() {
    wait("bad", "good", "also good")
    hub.respond = { if (it.body.contains("bad")) TestHub.problem(500) else null }
    assertFalse(deliver())
    assertFalse(deliver())
    assertEquals(listOf("bad", "good", "also good", "bad"), titles())
    assertEquals(1, outbox.size)
  }

  @Test
  fun `a hub without its database loses nothing`() {
    wait("a", "b", "c")
    hub.respond = { TestHub.problem(500) }
    repeat(20) { assertFalse(deliver()) }
    assertEquals(3, outbox.size)
    hub.respond = { null }
    hub.requests.clear()
    assertTrue(deliver())
    assertEquals(setOf("a", "b", "c"), titles().toSet())
  }

  @Test
  fun `two deliveries at the same time send everything once`() = runBlocking {
    val names = (1..30).map { "n$it" }
    wait(*names.toTypedArray())
    assertEquals(List(3) { true }, List(3) { async(Dispatchers.IO) { delivery.deliverAll() } }.awaitAll())
    assertEquals(names, titles())
  }

  @Test
  fun `a cancelled delivery loses nothing and frees the way`() = runBlocking {
    wait("a")
    hub.respond = { if (it.path.endsWith("/notifications")) TestHub.silence() else null }
    val delivering = async { delivery.deliverAll() }
    withTimeout(5_000) {
      while (hub.mirrored.isEmpty()) delay(10)
      delivering.cancelAndJoin()
    }
    assertEquals(1, outbox.size)
    hub.respond = { null }
    assertTrue(delivery.deliverAll())
    assertEquals(0, outbox.size)
  }

  @Test
  fun `a change of hub during a delivery sends nothing to the new hub`() {
    wait("private", "also private")
    TestHub().use { other ->
      hub.respond = {
        if (it.path.endsWith("/notifications")) fixture.settings.useHub(other.url)
        null
      }
      assertTrue(deliver())
      assertEquals(listOf("private"), titles())
      assertTrue(other.requests.isEmpty())
    }
  }
}
