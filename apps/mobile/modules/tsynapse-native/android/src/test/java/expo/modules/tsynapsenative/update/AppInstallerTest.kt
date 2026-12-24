package expo.modules.tsynapsenative.update

import android.app.Application
import android.content.Intent
import android.content.pm.ApplicationInfo
import android.content.pm.PackageInfo
import android.content.pm.PackageInstaller.SessionParams
import android.content.pm.PackageManager
import android.content.pm.Signature
import android.content.pm.SigningInfo
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.transfers.hex
import expo.modules.tsynapsenative.transfers.sha256
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.io.File

@RunWith(RobolectricTestRunner::class)
class AppInstallerTest {
  private val sessions = context.packageManager.packageInstaller
  private val offer = OfferedApp("1.2.3", "tsynapse-android-arm64.apk", 200, "c".repeat(64), 6, "a".repeat(64))

  private fun apk() = File(context.cacheDir, "new.apk").apply { writeText("an app") }

  @Test
  fun `Android gets the app for this package and is asked not to disturb the owner`() {
    assertNull(runBlocking { AppInstaller(context).install(apk(), offer, false) })
    assertEquals(context.packageName, sessions.mySessions.single().appPackageName)
    val asked = sessionFor(context.packageName, offer.size, isAwaited = false)
    val field = { name: String -> SessionParams::class.java.getField(name).get(asked) }
    assertEquals(context.packageName, field("appPackageName"))
    assertEquals(offer.size, field("sizeBytes"))
    assertEquals(SessionParams.USER_ACTION_NOT_REQUIRED, field("requireUserAction"))
  }

  @Test
  fun `Android hurries when somebody waits for the new app`() {
    val scenarioOf = { isAwaited: Boolean ->
      SessionParams::class.java.getField("installScenario").get(sessionFor(context.packageName, 6, isAwaited))
    }
    assertEquals(PackageManager.INSTALL_SCENARIO_FAST, scenarioOf(true))
    assertEquals(PackageManager.INSTALL_SCENARIO_DEFAULT, scenarioOf(false))
  }

  @Test
  fun `a second try drops the session of the first one`() {
    val installer = AppInstaller(context)
    runBlocking { repeat(2) { installer.install(apk(), offer, false) } }
    assertEquals(1, sessions.mySessions.size)
  }

  @Test
  fun `the answer of Android names the release`() {
    assertNull(runBlocking { AppInstaller(context).install(apk(), offer, false) })
    val id = sessions.mySessions.single().sessionId
    shadowOf(sessions).setSessionFails(id)
    val told = shadowOf(context as Application).broadcastIntents.last()
    assertEquals(InstallAnswer::class.java.name, told.component?.className)
    assertEquals(offer.sha256, told.getStringExtra("sha256"))
    assertEquals(offer.release, told.getStringExtra("release"))
  }

  @Test
  fun `the question of Android is read from its answer`() {
    val question = Intent("android.content.pm.action.CONFIRM")
    assertEquals(question.action, confirmationIn(Intent().putExtra(Intent.EXTRA_INTENT, question))?.action)
  }

  @Test
  fun `the app knows its own version and certificate`() {
    val signer = Signature("0a0b")
    val signing = SigningInfo()
    shadowOf(signing).setSignatures(arrayOf(signer))
    val info: PackageInfo = context.packageManager.getPackageInfo(context.packageName, 0)
    info.longVersionCode = 514_834
    info.versionName = "2026-12-24-ba9876543210"
    info.signingInfo = signing
    info.applicationInfo?.flags = 0
    shadowOf(context.packageManager).installPackage(info)
    val own = PhonePackages(context).installed()
    val certificate = sha256().apply { update(signer.toByteArray()) }.hex()
    val expected = AppIdentity(context.packageName, 514_834, "2026-12-24-ba9876543210", setOf(certificate))
    assertEquals(expected, own)
  }

  @Test
  fun `a debuggable app is a test build`() {
    val info = context.packageManager.getPackageInfo(context.packageName, 0)
    info.applicationInfo?.flags = ApplicationInfo.FLAG_DEBUGGABLE
    shadowOf(context.packageManager).installPackage(info)
    assertTrue(PhonePackages(context).installed().isTestBuild)
  }
}
