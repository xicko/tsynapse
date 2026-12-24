package expo.modules.tsynapsenative.update

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf

private const val QUESTION = "Do you want to update tsynapse?"

@RunWith(RobolectricTestRunner::class)
class UpdateQuestionTest {
  private val test = UpdatesFixture()
  private val application = shadowOf(context as Application)
  private val notifications = context.getSystemService(NotificationManager::class.java)

  @Before
  fun allowNotifications() {
    application.grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    val screen = ComponentName(context.packageName, "${context.packageName}.MainActivity")
    val isInLauncher = IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) }
    shadowOf(context.packageManager).run {
      addActivityIfNotPresent(screen)
      addIntentFilterForActivity(screen, isInLauncher)
    }
  }

  @After
  fun close() = test.close()

  private fun notice(): Notification? = notifications.activeNotifications.singleOrNull()?.notification

  private fun title(): String? = notice()?.extras?.getString("android.title")

  private fun intentOf(label: String): Intent =
    shadowOf(checkNotNull(notice()).actions.single { it.title == label }.actionIntent).savedIntent

  @Test
  fun `a phone that nobody uses asks first and installs after ten minutes without an answer`() {
    assertEquals(Step.WAITS_FOR_REST, test.follow())
    assertEquals(QUESTION, title())
    assertEquals(listOf("Update now", "Later"), notice()?.actions?.map { it.title })
    assertEquals(1, test.plans.later)
    test.minutesPass(9)
    assertEquals(Step.WAITS_FOR_REST, test.follow())
    assertEquals(1, test.plans.later)
    test.minutesPass(1)
    assertEquals(Step.INSTALLING, test.follow())
    assertEquals(listOf(false), test.installer.awaited)
    test.updates.wasReplaced()
    assertEquals("tsynapse is updated", title())
  }

  @Test
  fun `later means tomorrow, also with the phone unused and after a restart of the app`() {
    test.follow()
    val later = intentOf("Later")
    assertEquals(UpdateAction.LATER, UpdateAction.of(later))
    test.updates.putOff(checkNotNull(later.getStringExtra("sha256")))
    assertNull(notice())
    assertEquals(Step.PUT_OFF, test.updates.view.value.step)
    test.minutesPass(60)
    test.updates = test.startProcess()
    assertEquals(Step.PUT_OFF, test.follow())
    assertNull(notice())
    test.aDayPasses()
    assertEquals(Step.WAITS_FOR_REST, test.follow())
    assertEquals(QUESTION, title())
    assertTrue(test.installer.installed.isEmpty())
  }

  @Test
  fun `a press in the notification installs at once and shows that it works`() {
    test.follow()
    val now = intentOf("Update now")
    assertEquals(UpdateAction.NOW, UpdateAction.of(now))
    test.updates.installFromNotice(checkNotNull(now.getStringExtra("release")))
    assertEquals("tsynapse is being updated", title())
    assertEquals(Step.INSTALLING, test.follow())
    assertEquals(listOf(true), test.installer.awaited)
    test.androidSays(PackageInstaller.STATUS_FAILURE_INCOMPATIBLE, "INSTALL_FAILED_OLDER_SDK")
    assertEquals("tsynapse was not updated", title())
    assertEquals("tsynapse://settings", shadowOf(notice()?.contentIntent).savedIntent.dataString)
  }

  @Test
  fun `a hub that went away after the press is told`() {
    test.follow()
    test.updates.installFromNotice("2026-12-24-ba9876543210")
    test.hub.list = { TestHub.problem(503) }
    assertEquals(Step.HUB_AWAY, test.follow())
    assertEquals("tsynapse was not updated", title())
  }

  @Test
  fun `with the switch off it asks once a day and never installs by itself`() {
    test.updates.isByItself = false
    assertEquals(Step.SWITCHED_OFF, test.follow())
    assertEquals(QUESTION, title())
    notifications.cancelAll()
    test.minutesPass(60)
    assertEquals(Step.SWITCHED_OFF, test.follow())
    assertNull(notice())
    test.aDayPasses()
    assertEquals(Step.SWITCHED_OFF, test.follow())
    assertEquals(QUESTION, title())
    assertTrue(test.hub.ranges.isEmpty() && test.installer.installed.isEmpty())
    assertEquals(0, test.plans.later)
  }

  @Test
  fun `the open app asks itself, so no notification is shown`() {
    test.updates.appIsInFront(true)
    assertEquals(Step.WAITS_FOR_REST, test.follow())
    assertNull(notice())
    test.updates.later()
    assertEquals(Step.PUT_OFF, test.follow())
    test.updates.installNow()
    assertEquals(Step.INSTALLING, test.follow())
  }

  @Test
  fun `the question goes away when the app is opened`() {
    test.follow()
    test.updates.appIsInFront(true)
    assertNull(notice())
  }

  @Test
  fun `later does not stop an install that already runs`() {
    test.updates.installNow()
    assertEquals(Step.INSTALLING, test.follow())
    test.updates.later()
    assertEquals(Step.INSTALLING, test.updates.view.value.step)
  }

  @Test
  fun `the app comes back only when it was on the screen until Android closed it`() {
    test.updates.appIsInFront(true)
    test.updates.installNow()
    test.follow()
    test.updates.appIsInFront(false)
    test.updates.wasReplaced()
    assertEquals(0, test.openedAgain)
    test.updates = test.startProcess()
    test.updates.appIsInFront(true)
    test.updates.installNow()
    test.follow()
    test.updates.wasReplaced()
    assertEquals(1, test.openedAgain)
  }

  @Test
  fun `the app knows how long the last install took`() {
    assertNull(test.updates.lastTook)
    test.updates.installNow()
    test.follow()
    test.minutesPass(1)
    test.updates.wasReplaced()
    assertEquals(60_000L, test.updates.lastTook)
    test.updates.wasReplaced()
    assertEquals(60_000L, test.updates.lastTook)
  }
}
