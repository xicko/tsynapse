package expo.modules.tsynapsenative.transfers

import android.app.ActivityManager
import android.app.ApplicationExitInfo
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowActivityManager.ApplicationExitInfoBuilder

@RunWith(RobolectricTestRunner::class)
class StopTest {
  private val test = TransfersFixture()
  private val content = bytes(4_500)

  @After
  fun close() = test.close()

  private fun endProcess(description: String, at: Long, reason: Int = ApplicationExitInfo.REASON_USER_REQUESTED) {
    val ending = ApplicationExitInfoBuilder.newBuilder()
      .setProcessName(context.packageName)
      .setReason(reason)
      .setDescription(description)
      .setTimestamp(at)
      .build()
    shadowOf(context.getSystemService(ActivityManager::class.java)).addApplicationExitInfo(ending)
    test.killProcess()
    runBlocking { test.transfers.engine.look() }
  }

  private fun stop(at: Long) = endProcess("fully stop ${context.packageName}/0 by user request", at)

  @Test
  fun `a stop in the Task Manager holds until the owner continues`() {
    test.upload("film.mp4", content)
    stop(at = 1)
    test.hold()
    assertEquals(State.PAUSED, test.find("film.mp4")?.state)
    assertEquals(Problem.APP_STOPPED, test.find("film.mp4")?.problem)
    assertTrue(test.hub.calls.isEmpty())
    runBlocking { test.transfers.engine.goOn(listOf("film.mp4")) }
    assertEquals(Outcome.SENT, test.waitForEnd("film.mp4"))
    assertArrayEquals(content, test.hub.content("film.mp4"))
  }

  @Test
  fun `the same stop counts once and the next one again`() {
    stop(at = 1)
    test.upload("film.mp4", content)
    test.killProcess()
    runBlocking { test.transfers.engine.look() }
    assertEquals(State.RUNNABLE, test.find("film.mp4")?.state)
    stop(at = 2)
    assertEquals(State.PAUSED, test.find("film.mp4")?.state)
  }

  @Test
  fun `another end of the process changes nothing`() {
    test.upload("film.mp4", content)
    endProcess("remove task", at = 1)
    endProcess("", at = 2, reason = ApplicationExitInfo.REASON_LOW_MEMORY)
    assertEquals(State.RUNNABLE, test.find("film.mp4")?.state)
  }
}
