package expo.modules.tsynapsenative.failures

import android.app.ActivityManager
import android.app.ApplicationExitInfo
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowActivityManager.ApplicationExitInfoBuilder

internal fun appEnded(at: Long, reason: Int, process: String = context.packageName) {
  val exit = ApplicationExitInfoBuilder.newBuilder().setProcessName(process).setReason(reason).setTimestamp(at).build()
  shadowOf(context.getSystemService(ActivityManager::class.java)).addApplicationExitInfo(exit)
}

@RunWith(RobolectricTestRunner::class)
class AppFailuresTest {
  private val database = ServiceDatabase(context)
  private var now = 0L
  private val failures = AppFailures(context, database) { now }

  @After
  fun close() = database.close()

  @Test
  fun `each way to fail is told, the newest first, and a usual end is none`() {
    appEnded(at = 1, ApplicationExitInfo.REASON_CRASH)
    appEnded(at = 2, ApplicationExitInfo.REASON_CRASH_NATIVE)
    appEnded(at = 3, ApplicationExitInfo.REASON_LOW_MEMORY)
    appEnded(at = 4, ApplicationExitInfo.REASON_USER_REQUESTED)
    appEnded(at = 5, ApplicationExitInfo.REASON_ANR)
    appEnded(at = 6, ApplicationExitInfo.REASON_CRASH, process = "${context.packageName}:other")
    appEnded(at = 7, ApplicationExitInfo.REASON_INITIALIZATION_FAILURE)
    val all = listOf(FailureKind.FAILED_START, FailureKind.NO_ANSWER, FailureKind.NATIVE_CRASH, FailureKind.CRASH)
    assertEquals(all, failures.since(0).map { it.kind })
    assertEquals(listOf(7L, 5L), failures.since(5).map { it.at })
  }

  @Test
  fun `a page that failed is remembered although the app went on`() {
    appEnded(at = 10, ApplicationExitInfo.REASON_CRASH)
    now = 20
    failures.pageFailed()
    assertEquals(listOf(FailureKind.PAGE, FailureKind.CRASH), failures.since(0).map { it.kind })
    assertFalse(FailureKind.PAGE.endedTheApp)
    now = 30
    failures.pageFailed()
    assertEquals(listOf(AppFailure(30, FailureKind.PAGE)), failures.since(21))
    assertTrue(failures.since(31).isEmpty())
    assertEquals(listOf(30L, 20L, 10L), failures.since(0).map { it.at })
    repeat(9) { failures.pageFailed() }
    assertEquals(5, failures.since(11).size)
  }

  @Test
  @Config(sdk = [28])
  fun `an older Android tells no ends, and that is known`() {
    failures.pageFailed()
    assertFalse(failures.knowsEnds)
    assertEquals(listOf(FailureKind.PAGE), failures.since(0).map { it.kind })
  }
}
