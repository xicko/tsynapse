package expo.modules.tsynapsenative.locked

import android.Manifest
import android.app.Application
import android.app.Notification
import android.app.NotificationManager
import android.content.Intent
import android.os.Bundle
import android.os.Looper
import android.os.UserManager
import android.provider.Settings
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.push.RecentWithdrawals
import expo.modules.tsynapsenative.push.Withdrawal
import expo.modules.tsynapsenative.schedule.RestartReceiver
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAppScreen
import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowApplication

private const val LINE = "Something waits on tsynapse. Unlock to see it"
private const val LINE_TAG = "tsynapse-before-unlock"

@RunWith(RobolectricTestRunner::class)
class BeforeUnlockTest {
  private val services = TestServices()
  private val service = Robolectric.buildService(PushService::class.java).get()
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val beforeUnlock = BeforeUnlock(context)

  @Before
  fun prepare() {
    RecentWithdrawals.forgetAll()
    installAppScreen()
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    services.current.settings.useHub(services.hub.url)
  }

  @After
  fun close() = services.close()

  private fun receive(vararg values: Pair<String, String>) = service.onMessageReceived(
    RemoteMessage(
      Bundle().apply {
        putLong("google.sent_time", System.currentTimeMillis())
        values.forEach { (name, value) -> putString(name, value) }
      },
    ),
  )

  private fun receiveNote() =
    receive("key" to "note:1", "id" to "1", "title" to "desk", "body" to "Buy milk", "category" to "note")

  private fun isUnlocked(unlocked: Boolean) =
    shadowOf(context.getSystemService(UserManager::class.java)).setUserUnlocked(unlocked)

  private fun restart(start: Int = 1) {
    notifications.cancelAll()
    Settings.Global.putInt(context.contentResolver, Settings.Global.BOOT_COUNT, start)
    isUnlocked(false)
  }

  private fun shown() = notifications.activeNotifications.associate { it.tag to it.notification }

  private val Notification.isSilent: Boolean
    get() = groupAlertBehavior == Notification.GROUP_ALERT_SUMMARY

  private fun announce(action: String, vararg extras: Pair<String, String>) {
    context.sendBroadcast(
      Intent(action).setPackage(context.packageName).apply { extras.forEach { (name, value) -> putExtra(name, value) } },
    )
    shadowOf(Looper.getMainLooper()).idle()
  }

  @Test
  fun `what waits from before the restart is one silent line without a word of it`() {
    receiveNote()
    restart()
    announce(Intent.ACTION_LOCKED_BOOT_COMPLETED)
    waitUntil("the line is there") { LINE_TAG in shown() }
    val line = shown().values.single()
    assertEquals(LINE, line.extras.getString(Notification.EXTRA_TEXT))
    assertNull(line.extras.getString(Notification.EXTRA_TITLE))
    assertEquals(Notification.VISIBILITY_PUBLIC, line.visibility)
    assertTrue(line.isSilent)
    val readable = context.createDeviceProtectedStorageContext().dataDir.walk().filter { it.isFile }.toList()
    assertTrue(readable.isNotEmpty())
    assertTrue(readable.all { it.readText().matches(Regex("\\d+")) })
  }

  @Test
  fun `nothing is said when nothing waits`() {
    receiveNote()
    services.current.arriving.takeBack(Withdrawal(listOf("note:1"), sentAt = System.currentTimeMillis()))
    restart()
    beforeUnlock.phoneStarted()
    assertTrue(shown().isEmpty())
  }

  @Test
  fun `what is over by now does not wait`() {
    receiveNote()
    restart()
    BeforeUnlock(context, now = { System.currentTimeMillis() + 8 * 24 * 60 * 60_000L }).phoneStarted()
    assertTrue(shown().isEmpty())
  }

  @Test
  fun `another hub leaves nothing behind that waits`() {
    receiveNote()
    services.current.useHub("http://127.0.0.1:1")
    restart()
    beforeUnlock.phoneStarted()
    assertTrue(shown().isEmpty())
  }

  @Test
  fun `a message with a sound rings once after each restart`() {
    restart()
    announce("com.google.firebase.messaging.RECEIVE_DIRECT_BOOT", BEFORE_UNLOCK to "quietly")
    waitUntil("the line is there") { shown()[LINE_TAG]?.isSilent == true }
    announce("com.google.firebase.messaging.RECEIVE_DIRECT_BOOT", BEFORE_UNLOCK to "aloud")
    waitUntil("it rings") { shown()[LINE_TAG]?.isSilent == false }
    notifications.cancelAll()
    beforeUnlock.heard("aloud")
    assertTrue(shown().getValue(LINE_TAG).isSilent)
    restart(start = 2)
    beforeUnlock.heard("aloud")
    assertFalse(shown().getValue(LINE_TAG).isSilent)
  }

  @Test
  fun `the line leaves when nothing waits any more, unless the phone itself keeps something`() {
    restart()
    beforeUnlock.heard("quietly")
    beforeUnlock.heard("nothing")
    assertTrue(shown().isEmpty())
    isUnlocked(true)
    receiveNote()
    restart()
    beforeUnlock.phoneStarted()
    beforeUnlock.heard("nothing")
    assertEquals(setOf(LINE_TAG), shown().keys)
  }

  @Test
  fun `an unlocked phone never shows the line`() {
    receiveNote()
    notifications.cancelAll()
    beforeUnlock.phoneStarted()
    beforeUnlock.heard("aloud")
    receive(BEFORE_UNLOCK to "aloud")
    assertTrue(shown().isEmpty())
  }

  @Test
  fun `after the unlock the real ones are back and the line is gone`() {
    receiveNote()
    restart()
    beforeUnlock.phoneStarted()
    isUnlocked(true)
    services.startProcess()
    RestartReceiver().onReceive(context, Intent(Intent.ACTION_BOOT_COMPLETED))
    waitUntil("only the real one is there") { shown().keys == setOf("note:1") }
  }

  @Test
  fun `only the process before the unlock starts without the app`() {
    val start = { LockedProcessFactory().instantiateApplication(javaClass.classLoader!!, OtherApplication::class.java.name) }
    ShadowApplication.setProcessName("org.example.app")
    assertEquals(OtherApplication::class.java, start().javaClass)
    ShadowApplication.setProcessName("org.example.app:locked")
    assertEquals(Application::class.java, start().javaClass)
  }
}

internal class OtherApplication : Application()
