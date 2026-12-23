package expo.modules.tsynapsenative.mirror

import android.app.AppOpsManager
import android.os.Build
import android.os.Process
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.wireless.RootShell
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

private const val SEES_CODES = "android:receive_sensitive_notifications"

@RunWith(RobolectricTestRunner::class)
class OneTimeCodesTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val su by lazy { FakeSu(folder.root) }
  private val codes by lazy { OneTimeCodes(context, RootShell(su.searchPath, patienceMillis = 5_000)) }

  private fun answerOfAndroid(mode: Int) =
    shadowOf(context.getSystemService(AppOpsManager::class.java))
      .setMode(SEES_CODES, Process.myUid(), context.packageName, mode)

  @Before
  fun hide() {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.VANILLA_ICE_CREAM) answerOfAndroid(AppOpsManager.MODE_IGNORED)
  }

  @Test
  fun `sees whether Android hides one-time codes`() {
    assertTrue(codes.areHidden)
    answerOfAndroid(AppOpsManager.MODE_ALLOWED)
    assertFalse(codes.areHidden)
  }

  @Test
  @Config(sdk = [34])
  fun `an older Android hides nothing`() = assertFalse(codes.areHidden)

  @Test
  fun `reading the state asks nobody for root`() {
    su.answers("started")
    assertTrue(codes.rootCanHelp)
    assertTrue(codes.areHidden)
    assertTrue(su.commands.isEmpty())
  }

  @Test
  fun `believes only what Android says afterwards`() = runBlocking {
    su.answers("started")
    assertEquals("failed", codes.showWithRoot())
    answerOfAndroid(AppOpsManager.MODE_ALLOWED)
    assertEquals("done", codes.showWithRoot())
    assertTrue(su.commands.all { context.packageName in it })
  }

  @Test
  fun `says when root was refused`() = runBlocking {
    su.answers("Permission denied")
    assertEquals("refused", codes.showWithRoot())
  }

  @Test
  fun `has no root on an ordinary phone`() = runBlocking {
    assertFalse(codes.rootCanHelp)
    assertEquals("refused", codes.showWithRoot())
  }
}
