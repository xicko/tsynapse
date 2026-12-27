package expo.modules.tsynapsenative.device

import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class FactsReporterTest {
  private val fixture = Fixture()
  private var now = 1_767_323_045_678
  private var facts = PhoneFacts("phone", "Acme Phone 6", "Android 16", "My phone", "1.2.0")
  private val reporter = FactsReporter(fixture.settings, fixture.link, { now }) { facts }

  @After
  fun close() = fixture.close()

  private fun report() = runBlocking { reporter.report() }

  private fun received() = fixture.hub.requests.filter { it.path.endsWith("/facts") }

  @Test
  fun `says what the phone is, once`() {
    assertTrue(report())
    val request = received().single()
    assertEquals("PUT /api/v1/devices/phone-1/facts", "${request.method} ${request.path}")
    assertEquals("Acme Phone 6", request.json.getString("model"))
    assertEquals("Android 16", request.json.getString("system"))
    assertFalse(request.json.getBoolean("receivesFiles"))
    assertFalse(request.json.getBoolean("receivesCopies"))
    assertFalse(request.json.getBoolean("receivesChats"))
    assertFalse(request.json.getBoolean("fetchesStraight"))
    assertEquals(9, request.json.length())
    assertTrue(report())
    assertEquals(1, received().size)
  }

  @Test
  fun `says it again after a change, after a day, and when the clock went back`() {
    report()
    facts = facts.copy(system = "Android 17")
    report()
    assertEquals("Android 17", received().last().json.getString("system"))
    now += TimeUnit.DAYS.toMillis(1) + 1
    report()
    assertEquals(3, received().size)
    now -= TimeUnit.DAYS.toMillis(30)
    report()
    assertEquals(4, received().size)
  }

  @Test
  fun `an older hub is asked once a day`() {
    fixture.hub.respond = { if (it.path.endsWith("/facts")) TestHub.problem(404) else null }
    assertTrue(report())
    assertTrue(report())
    assertEquals(1, received().size)
  }

  @Test
  fun `a hub that does not know phones that take files hears the rest`() {
    fixture.hub.respond = {
      if (it.path.endsWith("/facts") && it.json.has("receivesFiles")) TestHub.problem(422) else null
    }
    facts = facts.copy(receivesFiles = true)
    assertTrue(report())
    assertTrue(report())
    assertEquals(listOf(9, 8, 7, 6, 5), received().map { it.json.length() })
    assertEquals("Acme Phone 6", received().last().json.getString("model"))
  }

  @Test
  fun `a hub that does not know phones that take copies still hears that this one takes files`() {
    fixture.hub.respond = {
      if (it.path.endsWith("/facts") && it.json.has("receivesCopies")) TestHub.problem(422) else null
    }
    facts = facts.copy(receivesFiles = true, receivesCopies = true)
    assertTrue(report())
    assertEquals(listOf(9, 8, 7, 6), received().map { it.json.length() })
    assertTrue(received().last().json.getBoolean("receivesFiles"))
  }

  @Test
  fun `a hub that does not know chats still hears that this phone takes copies`() {
    fixture.hub.respond = {
      if (it.path.endsWith("/facts") && it.json.has("receivesChats")) TestHub.problem(422) else null
    }
    facts = facts.copy(receivesCopies = true, receivesChats = true)
    assertTrue(report())
    assertEquals(listOf(9, 8, 7), received().map { it.json.length() })
    assertTrue(received().first().json.getBoolean("receivesChats"))
    assertTrue(received().last().json.getBoolean("receivesCopies"))
  }

  @Test
  fun `a hub that does not know phones that fetch files straight hears the rest`() {
    fixture.hub.respond = {
      if (it.path.endsWith("/facts") && it.json.has("fetchesStraight")) TestHub.problem(422) else null
    }
    facts = facts.copy(receivesFiles = true, receivesCopies = true, fetchesStraight = true)
    assertTrue(report())
    assertTrue(received().last().json.has("receivesChats"))
    assertEquals(listOf(9, 8), received().map { it.json.length() })
    assertTrue(received().last().json.getBoolean("receivesCopies"))
  }

  @Test
  fun `this app takes chats`() = assertTrue(PhoneFacts.read(context, receivesFiles = false, receivesCopies = false).receivesChats)

  @Test
  fun `says that it takes files as soon as that changes`() {
    report()
    facts = facts.copy(receivesFiles = true)
    report()
    assertTrue(received().last().json.getBoolean("receivesFiles"))
  }

  @Test
  fun `a hub that is away gets it later`() {
    fixture.hub.close()
    assertFalse(report())
  }

  @Test
  fun `the maker is not said twice`() {
    assertEquals("Acme Phone 6", PhoneFacts.modelOf("Acme", "Phone 6"))
    assertEquals("Acme AB-C100", PhoneFacts.modelOf("acme", "AB-C100"))
    assertEquals("Acme 8", PhoneFacts.modelOf("acme", "Acme 8"))
    assertEquals("Phone 6", PhoneFacts.modelOf("", "Phone 6"))
  }

  @Test
  @Config(qualifiers = "sw411dp")
  fun `a small screen is a phone`() = assertEquals("phone", PhoneFacts.read(context, receivesFiles = false, receivesCopies = false).kind)

  @Test
  @Config(qualifiers = "sw720dp")
  fun `a large screen is a tablet`() = assertEquals("tablet", PhoneFacts.read(context, receivesFiles = false, receivesCopies = false).kind)
}
