package expo.modules.tsynapsenative.upkeep

import android.app.AppOpsManager
import android.os.Process
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.root.SetupStep
import expo.modules.tsynapsenative.schedule.UpkeepWorker
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

@RunWith(RobolectricTestRunner::class)
class PhoneRootTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val su by lazy { FakeSu(folder.root) }
  private val test by lazy { TestServices(su.searchPath) }
  private val root
    get() = test.current.phoneRoot

  @Before
  fun hideCodes() = answerAboutCodes(AppOpsManager.MODE_IGNORED)

  @After
  fun close() = test.close()

  private fun answerAboutCodes(mode: Int) = shadowOf(context.getSystemService(AppOpsManager::class.java))
    .setMode("android:receive_sensitive_notifications", Process.myUid(), context.packageName, mode)

  private fun agrees() {
    su.agrees()
    listOf("cmd", "pm").forEach { su.knows(it) }
    su.knowsScripts("echo result=done")
  }

  private fun use() = runBlocking { root.use() }

  private fun state(name: String) = root.state()?.get(name)

  private fun upkeep() = runBlocking { TestListenableWorkerBuilder<UpkeepWorker>(context).build().doWork() }

  @Test
  fun `a phone without root knows nothing of this`() {
    assertNull(root.state())
    assertEquals(RootResult.REFUSED, use())
    assertNull(root.state())
    assertEquals(0, test.active("upkeep").size)
  }

  @Test
  fun `one yes sets everything up and keeps looking after it`() {
    agrees()
    assertEquals("off", state("use"))
    assertEquals(0, su.timesAsked)
    assertEquals(RootResult.DONE, use())
    assertEquals("on", state("use"))
    assertEquals(1, su.timesAsked)
    val asked = su.commands.joinToString("\n")
    for (part in listOf("allow_listener", "deviceidle", "netpolicy", "RECEIVE_SENSITIVE", "AUTO_REVOKE", "REQUEST_INSTALL")) {
      assertTrue(part, part in asked)
    }
    assertEquals(1, test.active("upkeep").size)
    test.startProcess().start()
    assertEquals(1, test.active("upkeep").size)
  }

  @Test
  fun `a no of Magisk leaves everything as it was`() {
    su.refuses()
    assertEquals(RootResult.REFUSED, use())
    assertEquals("off", state("use"))
    assertEquals(0, test.active("upkeep").size)
  }

  @Test
  fun `a no in the background is shown and not asked again`() {
    agrees()
    use()
    test.startProcess()
    su.refuses()
    runBlocking { root.setUp(SetupStep.CODES) }
    assertEquals("refused", state("use"))
    val asked = su.timesAsked
    repeat(2) { upkeep() }
    assertEquals(asked, su.timesAsked)
    su.isGone()
    assertEquals("gone", state("use"))
  }

  @Test
  fun `codes that stay on this phone are no longer called missed, until somebody asks for them`() = runBlocking {
    fun isMissed() = test.current.mirrorState.toMap()["missesOneTimeCodes"]
    assertEquals(true, isMissed())
    root.keepCodesHere()
    assertEquals(false, isMissed())
    test.startProcess()
    assertEquals(false, isMissed())
    agrees()
    use()
    root.sendCodes(true)
    assertEquals(true, isMissed())
  }

  @Test
  fun `one-time codes follow their own switch`() = runBlocking {
    agrees()
    assertEquals(RootResult.REFUSED, root.sendCodes(false))
    use()
    su.forgetCommands()
    assertEquals(RootResult.DONE, root.sendCodes(false))
    assertEquals(false, state("sendsCodes"))
    assertTrue(su.commands.single().endsWith("RECEIVE_SENSITIVE_NOTIFICATIONS ignore"))
    assertEquals(RootResult.FAILED, root.sendCodes(true))
    answerAboutCodes(AppOpsManager.MODE_ALLOWED)
    assertEquals(RootResult.DONE, root.sendCodes(true))
    assertEquals(true, state("sendsCodes"))
  }

  @Test
  fun `turning it off ends the work and closes the shell`() {
    agrees()
    use()
    assertEquals(RootResult.DONE, runBlocking { root.stop() })
    assertEquals("off", state("use"))
    assertEquals(0, test.active("upkeep").size)
    su.forgetCommands()
    upkeep()
    assertEquals(emptyList<String>(), su.commands)
    assertFalse(runBlocking { root.setUp(SetupStep.BATTERY) })
  }
}
