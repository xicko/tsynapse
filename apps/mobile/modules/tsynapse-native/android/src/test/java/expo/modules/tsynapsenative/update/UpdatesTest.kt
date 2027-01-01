package expo.modules.tsynapsenative.update

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import okhttp3.mockwebserver.MockResponse
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.util.concurrent.TimeUnit

@RunWith(RobolectricTestRunner::class)
class UpdatesTest {
  private val test = UpdatesFixture()
  private val application = shadowOf(context as Application)
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val app = String(test.hub.app)

  @After
  fun close() = test.close()

  private fun allowNotifications() = application.grantPermissions(Manifest.permission.POST_NOTIFICATIONS)

  private fun shownNotices() = notifications.activeNotifications.map { it.notification }

  @Test
  fun `a newer version of the release is downloaded and installed`() {
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf(app), test.installer.installed)
    assertEquals("2026-12-24-ba9876543210", test.updates.view.value.offer?.release)
    assertTrue(shownNotices().isEmpty())
  }

  @Test
  fun `a hub without an app for this phone changes nothing`() {
    val older = JSONObject().put("version", "1.2.3").put("items", JSONArray())
    test.answers(older)
    assertEquals(UpdateStep.NOT_OFFERED, test.follow())
    test.offers { put("arch", "amd64") }
    assertEquals(UpdateStep.NOT_OFFERED, test.follow())
    test.offers { put("os", "darwin") }
    assertEquals(UpdateStep.NOT_OFFERED, test.follow())
    test.offers { put("name", "../../databases/services") }
    assertEquals(UpdateStep.NOT_OFFERED, test.follow())
    test.hub.list = { TestHub.problem(404) }
    assertEquals(UpdateStep.NOT_OFFERED, test.follow())
    test.hub.list = { MockResponse().setResponseCode(404).setHeader("Content-Type", "text/html").setBody("a hotel") }
    assertEquals(UpdateStep.HUB_AWAY, test.follow())
    test.hub.list = { TestHub.problem(503) }
    assertEquals(UpdateStep.HUB_AWAY, test.follow())
    assertTrue(test.hub.ranges.isEmpty() && test.installer.installed.isEmpty())
  }

  @Test
  fun `the same version and an older one are not installed`() {
    for (offered in listOf(100, 99)) {
      test.offers { put("versionCode", offered) }
      assertEquals(UpdateStep.CURRENT, test.follow())
    }
    assertTrue(test.hub.ranges.isEmpty())
  }

  @Test
  fun `an app with another key does not follow`() {
    test.packages.own = test.packages.own.copy(certificates = setOf("d".repeat(64)))
    test.updates.installNow()
    assertEquals(UpdateStep.OTHER_KEY, test.follow())
    test.packages.own = test.packages.own.copy(certificates = setOf(releaseKey), isTestBuild = true)
    test.updates.installNow()
    assertEquals(UpdateStep.TEST_BUILD, test.follow())
    assertTrue(test.hub.ranges.isEmpty() && test.installer.installed.isEmpty())
  }

  @Test
  fun `what the hub sends is not trusted before it is checked`() {
    val right = checkNotNull(test.packages.offered)
    val wrong = listOf(
      right.copy(certificates = setOf("d".repeat(64))),
      right.copy(certificates = setOf(releaseKey, "d".repeat(64))),
      right.copy(packageName = "org.example.app"),
      right.copy(versionCode = 201),
      right.copy(versionCode = 99),
      null,
    )
    for (found in wrong) {
      test.packages.offered = found
      test.aDayPasses()
      assertEquals("$found", UpdateStep.UNTRUSTED, test.follow())
    }
    assertTrue(test.installer.installed.isEmpty())
    assertEquals(wrong.size, test.hub.ranges.size)
  }

  @Test
  fun `an app that cannot be trusted is not fetched again all day`() {
    test.packages.offered = null
    repeat(3) { assertEquals(UpdateStep.UNTRUSTED, test.follow()) }
    assertEquals(1, test.hub.ranges.size)
    test.updates.installNow()
    assertEquals(UpdateStep.UNTRUSTED, test.follow())
    assertEquals(2, test.hub.ranges.size)
  }

  @Test
  fun `nothing happens with the switch off, but a press still installs`() {
    test.updates.isByItself = false
    assertEquals(1, test.plans.now)
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertTrue(test.hub.ranges.isEmpty())
    test.updates.installNow()
    assertEquals(2, test.plans.now)
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf(app), test.installer.installed)
  }

  @Test
  fun `waits while the app is open and some time after it`() {
    test.updates.appIsInFront(true)
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertEquals(0, test.plans.later)
    test.updates.appIsInFront(false)
    assertEquals(1, test.plans.later)
    test.uptime += TimeUnit.MINUTES.toMillis(9)
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    test.uptime += TimeUnit.MINUTES.toMillis(1)
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(1, test.hub.ranges.size)
  }

  @Test
  fun `waits for transfers and for what was typed`() {
    test.transfersMove = true
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    test.transfersMove = false
    test.rest.hasUnfinishedWork = true
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertTrue(test.installer.installed.isEmpty())
    test.rest.hasUnfinishedWork = false
    assertEquals(UpdateStep.INSTALLING, test.follow())
  }

  @Test
  fun `a press installs at once, also over mobile data and with the app open`() {
    test.isMetered = true
    test.updates.appIsInFront(true)
    assertEquals(UpdateStep.WAITS_FOR_WIFI, test.follow())
    assertTrue(test.updates.needsWifi && test.hub.ranges.isEmpty())
    test.updates.installNow()
    assertEquals(UpdateStep.DOWNLOADING, test.updates.view.value.step)
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf(app), test.installer.installed)
  }

  @Test
  fun `one press is enough when Android wants to ask the owner`() {
    test.memory.rememberTold(test.digest)
    test.minutesPass(10)
    allowNotifications()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.asksToConfirm()
    val notice = shownNotices().single()
    assertEquals("problems", notice.channelId)
    assertEquals("android.content.pm.action.CONFIRM", shadowOf(notice.contentIntent).savedIntent.action)
    assertEquals(UpdateStep.CONFIRM, test.follow())
    assertEquals(1, test.installer.installed.size)
    assertNull(application.nextStartedActivity)
    test.aDayPasses()
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    test.minutesPass(10)
    assertEquals(UpdateStep.INSTALLING, test.follow())
  }

  @Test
  fun `the question of Android opens at once after a press in the app`() {
    test.updates.appIsInFront(true)
    test.updates.installNow()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.asksToConfirm()
    assertEquals("android.content.pm.action.CONFIRM", application.nextStartedActivity.action)
    assertTrue(shownNotices().isEmpty())
    test.androidSays(PackageInstaller.STATUS_FAILURE_ABORTED, "User rejected permissions")
    assertEquals(UpdateStep.CONFIRM, test.updates.view.value.step)
  }

  @Test
  fun `an install that Android refuses is told and not repeated all day`() {
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.androidSays(PackageInstaller.STATUS_FAILURE_INCOMPATIBLE, "INSTALL_FAILED_OLDER_SDK")
    assertEquals(UpdateStep.REFUSED, test.follow())
    assertEquals("INSTALL_FAILED_OLDER_SDK", test.updates.view.value.detail)
    test.updates = test.startProcess()
    assertEquals(UpdateStep.REFUSED, test.follow())
    assertEquals("INSTALL_FAILED_OLDER_SDK", test.updates.view.value.detail)
    assertEquals(1, test.installer.installed.size)
    test.updates.installNow()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(2, test.installer.installed.size)
  }

  @Test
  fun `another look does not disturb an install that runs`() {
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(1, test.installer.installed.size)
    test.uptime += TimeUnit.MINUTES.toMillis(3)
    test.follow()
    assertEquals(2, test.installer.installed.size)
  }

  @Test
  fun `a press is seen at once, so the same failure is told again`() {
    test.follow()
    test.androidSays(PackageInstaller.STATUS_FAILURE_INCOMPATIBLE, "INSTALL_FAILED_OLDER_SDK")
    test.updates.installNow()
    assertEquals(UpdateStep.DOWNLOADING, test.updates.view.value.step)
    assertNull(test.updates.view.value.detail)
    test.hub.list = { TestHub.problem(503) }
    assertEquals(UpdateStep.HUB_AWAY, test.follow())
  }

  @Test
  fun `a full phone is told`() {
    test.freeSpace = 1L shl 20
    assertEquals(UpdateStep.PHONE_FULL, test.follow())
    assertTrue(test.hub.ranges.isEmpty())
    test.freeSpace = Long.MAX_VALUE
    test.phoneIsFull()
    assertEquals(UpdateStep.PHONE_FULL, test.follow())
    test.installer.problem = null
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.androidSays(PackageInstaller.STATUS_FAILURE_STORAGE)
    assertEquals(UpdateStep.PHONE_FULL, test.updates.view.value.step)
  }

  @Test
  fun `after the update the file is gone, and only a press is answered with a notice`() {
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.asksToConfirm()
    allowNotifications()
    test.updates.wasReplaced()
    assertTrue(shownNotices().isEmpty())
    assertFalse(context.cacheDir.resolve("update").list().orEmpty().any())

    test.updates.installNow()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.updates.wasReplaced()
    assertEquals("tsynapse is updated", shownNotices().single().extras.getString("android.title"))
  }
}
