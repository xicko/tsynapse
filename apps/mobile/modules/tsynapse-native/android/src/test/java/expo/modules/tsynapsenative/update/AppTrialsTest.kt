package expo.modules.tsynapsenative.update

import android.Manifest
import android.app.Application
import android.app.ApplicationExitInfo
import android.app.NotificationManager
import expo.modules.tsynapsenative.failures.appEnded
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.context
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
class AppTrialsTest {
  private val test = UpdatesFixture()

  @After
  fun close() = test.close()

  private fun lastRun(): JSONObject = test.hub.runs.last()

  private fun runsTheNewest() {
    test.packages.own = test.packages.own.copy(versionCode = 200, cameAt = test.now)
    test.updates.wasReplaced()
  }

  private fun opensFor(minutes: Long) {
    test.updates.appIsInFront(true)
    test.minutesPass(minutes)
    test.updates.appIsInFront(false)
  }

  @Test
  fun `waits while another phone tries the version, and loads nothing`() {
    test.hubSays(goes = false)
    assertEquals(UpdateStep.WAITS_FOR_TRIAL, test.follow())
    assertEquals(Trial("trying", "Bench", 180, 300), test.updates.view.value.trial)
    assertTrue(test.hub.ranges.isEmpty())
    test.hubSays(goes = true, state = "passed")
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(listOf(false, false, true), test.hub.runs.map { it.getJSONObject("next").getBoolean("ready") })
  }

  @Test
  fun `another phone may take the turn while this one waits for rest`() {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    val notices = context.getSystemService(NotificationManager::class.java)
    test.hubSays(goes = true)
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    assertEquals(1, notices.activeNotifications.size)
    test.minutesPass(10)
    test.hub.turn = { TestHub.json("""{"goes":${test.hub.runs.size == 2},"state":"trying"}""") }
    assertEquals(UpdateStep.WAITS_FOR_TRIAL, test.follow())
    assertTrue(test.installer.installed.isEmpty())
    assertEquals(0, notices.activeNotifications.size)
  }

  @Test
  fun `a press never asks the hub`() {
    test.hubSays(goes = false, state = "failed")
    assertEquals(UpdateStep.WAITS_FOR_TRIAL, test.follow())
    test.updates.installNow()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertEquals(1, test.hub.runs.size)
  }

  @Test
  fun `an app that does not work never waits for a newer version`() {
    test.hubSays(goes = false)
    test.updates.offerRepair()
    assertEquals(UpdateStep.INSTALLING, test.follow())
    assertTrue(test.hub.runs.all { it.getBoolean("follows") && !it.has("next") })
  }

  @Test
  fun `a hub that knows no trials holds nobody`() {
    for (status in listOf(404, 422)) {
      test.hub.turn = { TestHub.problem(status) }
      test.updates = test.startProcess()
      assertEquals("$status", UpdateStep.INSTALLING, test.follow())
    }
  }

  @Test
  fun `an answer that says nothing about the trial installs nothing`() {
    val page = TestHub.json("<html>").setHeader("Content-Type", "text/html")
    for (answer in listOf(500, 403, 503).map(TestHub::problem) + page) {
      test.hub.turn = { answer }
      assertEquals(answer.status, UpdateStep.HUB_AWAY, test.follow())
    }
    assertTrue(test.installer.installed.isEmpty())
    test.hubSays(goes = true)
    assertEquals(UpdateStep.INSTALLING, test.follow())
  }

  private fun whileTheHubAnswers(goes: Boolean, happens: () -> Unit) {
    test.hub.turn = {
      val isReady = lastRun().getJSONObject("next").getBoolean("ready")
      if (isReady) happens()
      TestHub.json("""{"goes":${goes || !isReady},"state":"trying"}""")
    }
  }

  @Test
  fun `what the owner does while the hub answers counts`() {
    whileTheHubAnswers(goes = true) { test.updates.appIsInFront(true) }
    assertEquals(UpdateStep.WAITS_FOR_REST, test.follow())
    test.updates.appIsInFront(false)
    test.minutesPass(10)
    whileTheHubAnswers(goes = true) { test.memory.isByItself = false }
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertTrue(test.installer.installed.isEmpty())
    test.memory.isByItself = true
    whileTheHubAnswers(goes = false) { test.updates.installNow() }
    assertEquals(UpdateStep.INSTALLING, test.follow())
  }

  @Test
  fun `the new version tells how long it was on the screen, and begins anew after a bad end`() {
    test.hubSays(goes = true)
    opensFor(minutes = 20)
    runsTheNewest()
    opensFor(minutes = 3)
    test.minutesPass(60)
    assertEquals(UpdateStep.CURRENT, test.follow())
    assertEquals(200, lastRun().getInt("versionCode"))
    assertEquals(3 * 60, lastRun().getInt("onScreenSeconds"))
    assertEquals(63 * 60, lastRun().getInt("quietSeconds"))
    assertEquals(0, lastRun().getInt("badEnds"))

    test.failures.pageFailed()
    appEnded(at = test.now + 1, ApplicationExitInfo.REASON_CRASH)
    test.minutesPass(1)
    test.updates = test.startProcess()
    test.follow()
    assertEquals(2, lastRun().getInt("badEnds"))
    assertEquals(0, lastRun().getInt("onScreenSeconds"))
    test.updates.appIsInFront(true)
    test.minutesPass(2)
    test.follow()
    assertEquals(2 * 60, lastRun().getInt("onScreenSeconds"))
  }

  @Test
  fun `the hub hears of the new version soon while it is on trial`() {
    runsTheNewest()
    assertEquals(1, test.plans.now)
    test.hubSays(goes = true, state = "trying")
    test.follow()
    opensFor(minutes = 1)
    assertEquals(2, test.plans.now)
    test.hubSays(goes = true, state = "passed")
    test.follow()
    opensFor(minutes = 1)
    assertEquals(2, test.plans.now)
  }

  @Test
  fun `a phone that would not install says so, and a test build says nothing`() {
    test.hubSays(goes = true)
    test.updates.putOff(test.digest)
    assertEquals(UpdateStep.PUT_OFF, test.follow())
    assertFalse(lastRun().getBoolean("follows"))
    test.aDayPasses()
    test.updates.isByItself = false
    assertEquals(UpdateStep.SWITCHED_OFF, test.follow())
    assertFalse(lastRun().getBoolean("follows") || lastRun().has("next"))
    test.hub.runs.clear()
    test.packages.own = test.packages.own.copy(isTestBuild = true)
    assertEquals(UpdateStep.TEST_BUILD, test.follow())
    assertTrue(test.hub.runs.isEmpty())
    val looks = test.plans.now
    opensFor(minutes = 1)
    assertEquals(looks, test.plans.now)
  }

  @Test
  fun `a phone whose Android asks the owner gives the turn away`() {
    test.hubSays(goes = true)
    assertEquals(UpdateStep.INSTALLING, test.follow())
    test.asksToConfirm()
    assertEquals(UpdateStep.CONFIRM, test.follow())
    assertFalse(lastRun().getBoolean("follows") || lastRun().has("next"))
  }

  @Test
  @Config(sdk = [28])
  fun `an older Android says that it knows no ends`() {
    test.follow()
    assertFalse(lastRun().getBoolean("knowsEnds"))
  }
}
