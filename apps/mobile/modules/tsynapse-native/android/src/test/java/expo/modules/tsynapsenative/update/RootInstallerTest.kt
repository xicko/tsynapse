package expo.modules.tsynapsenative.update

import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootChoice
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.sha256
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

@RunWith(RobolectricTestRunner::class)
class RootInstallerTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val content = "the next version of the app"
  private val digest = sha256().apply { update(content.toByteArray()) }.hex()
  private val offer = OfferedApp("1.2.3", "app.apk", 200, "c".repeat(64), content.length.toLong(), digest)
  private val database = ServiceDatabase(context)
  private val memory = RootMemory(database)
  private val withoutRoot = FakeInstaller()
  private val su by lazy { FakeSu(folder.root) }
  private val apk by lazy { folder.newFile("it's new.apk").apply { writeText(content) } }
  private val installer by lazy {
    RootInstaller(AppOnPhone("com.example.app", 10_354), RootAccess(su.shell(), memory), memory, withoutRoot)
  }

  @Before
  fun agree() {
    su.agrees()
    su.knows("sha256sum", "/usr/bin/shasum -a 256 \"$1\"")
    su.knows("pm", "cat >'${su.file("installed").path}'\necho Success")
    memory.choice = RootChoice.AGREED
  }

  @After
  fun close() = database.close()

  private fun install() = runBlocking { installer.install(apk, offer, false) }

  private fun pmCalls() = su.commands.filter { it.startsWith("pm ") }

  @Test
  fun `root installs the app without a question and Android still sees this app as the one that installed it`() {
    withoutRoot.isAllowed = false
    assertTrue(installer.isAllowed)
    assertNull(install())
    assertEquals(listOf("pm install -r -i com.example.app --user 0 -S ${content.length}"), pmCalls())
    assertEquals(content, su.file("installed").readText())
    assertEquals(emptyList<String>(), withoutRoot.installed)
    assertEquals(listOf(RootDeed.APP_INSTALLED to "1.2.3"), memory.done.map { it.deed to it.detail })
  }

  @Test
  fun `root checks the file once more and does not install a changed one`() {
    apk.writeText("something else")
    install()
    assertEquals(emptyList<String>(), pmCalls())
    assertEquals(emptyList<RootDeed>(), memory.done.map { it.deed })
  }

  @Test
  fun `a no of Android is told and not tried another way`() {
    su.knows("pm", "cat >/dev/null\necho 'Failure [INSTALL_FAILED_VERSION_DOWNGRADE: older]'\nexit 1")
    val reason = "INSTALL_FAILED_VERSION_DOWNGRADE: older"
    assertEquals(InstallResult(PackageInstaller.STATUS_FAILURE, "1.2.3", digest, reason), install())
    su.knows("pm", "cat >/dev/null\necho 'Failure [INSTALL_FAILED_INSUFFICIENT_STORAGE]'\nexit 1")
    assertEquals(PackageInstaller.STATUS_FAILURE_STORAGE, install()?.status)
    assertEquals(emptyList<String>(), withoutRoot.installed)
    assertEquals(0, memory.done.size)
  }

  @Test
  fun `Android is asked the usual way when root is off, refuses or breaks`() {
    memory.choice = null
    withoutRoot.isAllowed = false
    assertFalse(installer.isAllowed)
    install()
    memory.choice = RootChoice.AGREED
    su.knows("pm", "kill -9 \$PPID; sleep 0.2")
    install()
    su.refuses()
    install()
    assertEquals(List(3) { content }, withoutRoot.installed)
    assertEquals(0, memory.done.size)
  }
}
