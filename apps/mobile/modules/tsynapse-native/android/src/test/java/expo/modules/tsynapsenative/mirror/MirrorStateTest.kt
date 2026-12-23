package expo.modules.tsynapsenative.mirror

import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.add
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waiting
import expo.modules.tsynapsenative.wireless.RootShell
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class MirrorStateTest {
  private val fixture = Fixture()
  private var clock = 1_767_323_045_678
  private val outbox = Outbox(fixture.database, now = { clock })
  private val state =
    MirrorState(outbox, context.packageManager, OneTimeCodes(context, RootShell(searchPath = "")), now = { clock })

  @After
  fun close() = fixture.close()

  @Test
  fun `says what waits since when`() {
    assertEquals(0, state.toMap()["waitingNotifications"])
    assertNull(state.toMap()["waitingSince"])
    outbox.add("a")
    val first = clock
    clock += 60_000
    outbox.add("b")
    assertEquals(2, state.toMap()["waitingNotifications"])
    assertEquals(first, state.toMap()["waitingSince"])
  }

  @Test
  fun `says what was left out of which app, but not forever`() {
    outbox.add(waiting("a", app = "org.example.mail"))
    val stored = clock
    outbox.leaveOut(1)
    val expected = mapOf("appName" to "org.example.mail", "count" to 1, "firstAt" to stored, "lastAt" to stored)
    assertEquals(listOf(expected), state.toMap()["leftOut"])
    clock += TimeUnit.DAYS.toMillis(31)
    assertEquals(emptyList<Any>(), state.toMap()["leftOut"])
    assertEquals(1L, outbox.leftOutInAll)
  }
}
