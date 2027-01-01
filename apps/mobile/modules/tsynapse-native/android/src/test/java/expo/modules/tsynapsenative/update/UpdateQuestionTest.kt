package expo.modules.tsynapsenative.update

import android.Manifest
import android.app.Application
import android.app.ApplicationExitInfo
import android.app.Notification
import android.app.NotificationManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.PackageInstaller
import expo.modules.tsynapsenative.failures.appEnded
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
import java.util.concurrent.TimeUnit

private const val QUESTION = "Do you want to update tsynapse?"
private const val REPAIR = "tsynapse stopped working. Do you want to update it?"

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
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertEquals(QUESTION, title())
    assertEquals(listOf("Update now", "Later"), notice()?.actions?.map { it.title })
    assertEquals(1, test.plans.later)
    test.minutesPass(9)
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertEquals(1, test.plans.later)
    test.minutesPass(1)
    assertEquals(UpdateStep.INSTALLING, test.follow())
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
    assertEquals(UpdateStep.PUT_OFF, test.updates.view.value.step)
    test.minutesPass(60)
    test.updates = test.startProcess()
    assertNull(test.updates.putOffAt)
    assertEquals(UpdateStep.PUT_OFF, test.follow())
    assertEquals(test.now - TimeUnit.HOURS.toMillis(1), test.updates.putOffAt)
    assertNull(notice())
    test.aDayPasses()
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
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
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf(true), test.installer.awaited)
    test.androidSays(PackageInstaller.STATUS_FAILURE_INCOMPATIBLE, "INSTALL_FAILED_OLDER_SDK")
    assertEquals("tsynapse was not updated", title())
    assertEquals("tsynapse://settings/about", shadowOf(notice()?.contentIntent).savedIntent.dataString)
  }

  @Test
  fun `a press asks once more while the app holds something unfinished`() {
    test.follow()
    test.rest.hasUnfinishedWork = true
    test.updates.installFromNotice("2026-12-24-ba9876543210")
    assertEquals("Update tsynapse anyway?", title())
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertTrue(test.installer.installed.isEmpty())
    val anyway = intentOf("Update anyway")
    assertEquals(UpdateAction.ANYWAY, UpdateAction.of(anyway))
    test.updates.installAnyway(checkNotNull(anyway.getStringExtra("release")))
    assertEquals(UpdateStep.INSTALLING, test.follow())
  }

  @Test
  fun `nothing says that an update runs, or that it failed, after the owner stopped it`() {
    test.follow()
    test.updates.installFromNotice("2026-12-24-ba9876543210")
    test.updates.appIsInFront(true)
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals("tsynapse is being updated", title())
    test.asksToConfirm()
    assertNull(notice())
    test.androidSays(PackageInstaller.STATUS_FAILURE_ABORTED, "User rejected permissions")
    test.hub.list = { TestHub.problem(503) }
    assertEquals(UpdateStep.HUB_AWAY, test.follow())
    assertNull(notice())
  }

  @Test
  fun `a hub that went away after the press is told`() {
    test.follow()
    test.updates.installFromNotice("2026-12-24-ba9876543210")
    test.hub.list = { TestHub.problem(503) }
    assertEquals(UpdateStep.HUB_AWAY, test.follow())
    assertEquals("tsynapse was not updated", title())
  }

  @Test
  fun `with the switch off it asks once a day and never installs by itself`() {
    test.updates.isByItself = false
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertEquals(QUESTION, title())
    notifications.cancelAll()
    test.minutesPass(60)
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertNull(notice())
    test.aDayPasses()
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertEquals(QUESTION, title())
    assertTrue(test.hub.ranges.isEmpty() && test.installer.installed.isEmpty())
    assertEquals(0, test.plans.later)
  }

  @Test
  fun `the open app asks itself, so no notification is shown`() {
    test.updates.appIsInFront(true)
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertNull(notice())
    test.updates.later()
    assertEquals(UpdateStep.PUT_OFF, test.follow())
    test.updates.installNow()
    assertEquals(UpdateStep.INSTALLING, test.follow())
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
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.updates.later()
    assertEquals(UpdateStep.INSTALLING, test.updates.view.value.step)
  }

  @Test
  fun `later and the switch still count while the new version loads, however long that takes`() {
    val answers = mapOf(
      UpdateStep.PUT_OFF to { test.updates.putOff(test.digest) },
      UpdateStep.SWITCHED_OFF to { test.updates.isByItself = false },
    )
    for ((step, answer) in answers) {
      test.hub.beforeContent = {
        answer()
        test.minutesPass(60)
      }
      test.updates.offerRepair()
      assertEquals(step, test.follow())
      assertEquals(step, test.follow())
      context.cacheDir.resolve("update").deleteRecursively()
    }
    assertEquals(2, test.hub.ranges.size)
    assertTrue(test.installer.installed.isEmpty())
    test.updates.installNow()
    assertEquals(UpdateStep.INSTALLING, test.follow())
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

  private fun endsAt(vararg minutesAgo: Long) = minutesAgo.forEach { ago ->
    appEnded(at = test.now - TimeUnit.MINUTES.toMillis(ago), ApplicationExitInfo.REASON_CRASH)
  }

  @Test
  fun `an app that ended twice offers the new version while it is in front, and again after later`() {
    test.follow()
    test.updates.later()
    assertEquals(UpdateStep.PUT_OFF, test.follow())
    endsAt(2, 1)
    test.updates.processStarted()
    assertEquals(1, test.plans.now)
    test.updates.appIsInFront(true)
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    test.updates.appIsInFront(false)
    test.updates.appIsInFront(true)
    assertEquals(REPAIR, title())
    assertEquals(listOf("Update now", "Later"), notice()?.actions?.map { it.title })
    test.updates.installFromNotice("2026-12-24-ba9876543210")
    assertEquals(UpdateStep.INSTALLING, test.follow())
  }

  @Test
  fun `it offers too with updates switched off and over mobile data`() {
    test.isMetered = true
    endsAt(2, 1)
    test.updates.processStarted()
    test.updates.appIsInFront(true)
    assertEquals(UpdateStep.WAITS_FOR_WIFI, test.follow())
    assertEquals(REPAIR, title())
    test.updates.putOff(test.digest)
    test.memory.isByItself = false
    test.updates.offerRepair()
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertEquals(REPAIR, title())
  }

  @Test
  fun `one end, old ends and ends that were answered ask for nothing`() {
    endsAt(30, 20, 1)
    test.updates.processStarted()
    assertEquals(0, test.plans.now)
    endsAt(0)
    test.updates.processStarted()
    test.updates.processStarted()
    assertEquals(1, test.plans.now)
  }
}
