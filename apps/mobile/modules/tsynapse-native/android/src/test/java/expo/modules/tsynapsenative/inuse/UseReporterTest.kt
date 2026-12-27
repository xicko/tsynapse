package expo.modules.tsynapsenative.inuse

import android.app.KeyguardManager
import android.os.Looper
import android.os.PowerManager
import expo.modules.tsynapsenative.hub.HubAnswer
import expo.modules.tsynapsenative.testing.Fixture
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val GLANCE = 3_000L
private const val MINUTE = 60_000L

@OptIn(ExperimentalCoroutinesApi::class)
@RunWith(RobolectricTestRunner::class)
class UseReporterTest {
  private val fixture = Fixture()
  private val settings = fixture.settings
  private val power = shadowOf(context.getSystemService(PowerManager::class.java))
  private val keyguard = shadowOf(context.getSystemService(KeyguardManager::class.java))
  private val told = mutableListOf<Boolean>()
  private var answer: HubAnswer = HubAnswer.Accepted(null, onTailnet = false)
  private var listenerIsThere = true

  @Before
  fun lock() {
    settings.tellsUse = true
    showScreen(false)
    keyguard.setKeyguardLocked(true)
  }

  @After
  fun close() = fixture.close()

  private fun TestScope.reporter() =
    UseReporter(settings, PhoneScreen(context), backgroundScope, { listenerIsThere }) { _, inUse ->
      told += inUse
      answer
    }.also { it.look() }

  private fun showScreen(isOn: Boolean) {
    power.turnScreenOn(isOn)
    shadowOf(Looper.getMainLooper()).idle()
  }

  private fun TestScope.unlock() {
    keyguard.setKeyguardLocked(false)
    showScreen(true)
    advanceTimeBy(GLANCE + 1)
  }

  private fun TestScope.putAway() {
    showScreen(false)
    keyguard.setKeyguardLocked(true)
    runCurrent()
  }

  @Test
  fun `says when the phone is unlocked and when its screen goes off`() = runTest {
    reporter()
    unlock()
    assertEquals(listOf(true), told)
    putAway()
    assertEquals(listOf(true, false), told)
    advanceTimeBy(60 * MINUTE)
    assertEquals(listOf(true, false), told)
  }

  @Test
  fun `says it again only shortly before the hub forgets it`() = runTest {
    reporter()
    unlock()
    advanceTimeBy(8 * MINUTE)
    assertEquals(1, told.size)
    advanceTimeBy(MINUTE)
    assertEquals(listOf(true, true), told)
  }

  @Test
  fun `a glance and a screen that lights up behind the lock send nothing`() = runTest {
    reporter()
    showScreen(true)
    advanceTimeBy(MINUTE)
    showScreen(false)
    keyguard.setKeyguardLocked(false)
    showScreen(true)
    advanceTimeBy(GLANCE - 1)
    putAway()
    advanceTimeBy(MINUTE)
    assertEquals(emptyList<Boolean>(), told)
  }

  @Test
  fun `sends nothing until the owner turned it on, and ends it when it is turned off`() = runTest {
    settings.tellsUse = false
    val reporter = reporter()
    unlock()
    assertEquals(emptyList<Boolean>(), told)
    reporter.switch(true)
    advanceTimeBy(GLANCE + 1)
    reporter.switch(false)
    runCurrent()
    assertEquals(listOf(true, false), told)
    putAway()
    unlock()
    assertEquals(listOf(true, false), told)
  }

  @Test
  fun `without the listener it counts only while the app is in front`() = runTest {
    listenerIsThere = false
    val reporter = reporter()
    unlock()
    assertEquals(emptyList<Boolean>(), told)
    reporter.appIsInFront(true)
    advanceTimeBy(GLANCE + 1)
    assertEquals(listOf(true), told)
    reporter.appIsInFront(false)
    runCurrent()
    assertEquals(listOf(true, false), told)
  }

  @Test
  fun `an app that comes and goes while the phone is in use sends nothing more`() = runTest {
    val reporter = reporter()
    unlock()
    repeat(3) {
      reporter.appIsInFront(true)
      advanceTimeBy(GLANCE + 1)
      reporter.appIsInFront(false)
      advanceTimeBy(GLANCE + 1)
    }
    assertEquals(listOf(true), told)
  }

  @Test
  fun `tries again each minute while the hub is away, and rests when an older hub refuses`() = runTest {
    answer = HubAnswer.Unreachable
    reporter()
    unlock()
    advanceTimeBy(MINUTE)
    assertEquals(listOf(true, true), told)
    answer = HubAnswer.Refused(422)
    advanceTimeBy(60 * MINUTE)
    assertEquals(listOf(true, true, true), told)
    putAway()
    assertEquals(listOf(true, true, true), told)
  }

  @Test
  fun `another hub hears nothing until it is turned on there`() = runTest {
    val reporter = reporter()
    unlock()
    settings.useHub("http://other.test:7420")
    reporter.look()
    runCurrent()
    putAway()
    unlock()
    assertEquals(listOf(true), told)
  }
}
