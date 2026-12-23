package expo.modules.tsynapsenative.wireless

import android.Manifest
import android.app.Application
import android.app.NotificationManager
import androidx.work.ListenableWorker.Result
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.schedule.AdbPortWorker
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.net.InetAddress
import java.net.ServerSocket

@RunWith(RobolectricTestRunner::class)
class PortWatchTest {
  private val test = TestServices()
  private val watch = test.current.portWatch
  private val notifications = context.getSystemService(NotificationManager::class.java)
  private val openToAll = ServerSocket(0, 50, InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1)))

  @Before
  fun useThePort() {
    shadowOf(context as Application).grantPermissions(Manifest.permission.POST_NOTIFICATIONS)
    test.current.settings.rememberAdbPort(openToAll.localPort)
  }

  @After
  fun close() {
    openToAll.close()
    test.close()
  }

  private fun runWorker() = runBlocking {
    assertEquals(Result.success(), TestListenableWorkerBuilder<AdbPortWorker>(context).build().doWork())
  }

  private fun isPlanned() = test.active("adb-port").isNotEmpty()

  private fun waitForNotice() = waitUntil("the notice is there") { notifications.activeNotifications.isNotEmpty() }

  @Test
  fun `says once that the port lost its limit`() {
    watch.start()
    waitForNotice()
    val shown = notifications.activeNotifications.single().notification
    assertEquals(Channels.DEVICES, shown.channelId)
    assertTrue(shown.extras.getString("android.text").orEmpty().contains("${openToAll.localPort}"))
    waitUntil("the watch ends") { !isPlanned() }
  }

  @Test
  fun `says nothing while the port is closed`() {
    openToAll.close()
    watch.start()
    runWorker()
    assertTrue(notifications.activeNotifications.isEmpty())
    assertTrue(isPlanned())
  }

  @Test
  fun `goes on watching when Android does not show the notice`() {
    shadowOf(context as Application).denyPermissions(Manifest.permission.POST_NOTIFICATIONS)
    watch.start()
    runWorker()
    assertTrue(isPlanned())
  }

  @Test
  fun `starts again with a new limit and ends when the owner closes the port`() {
    watch.start()
    waitForNotice()
    openToAll.close()
    watch.start()
    assertTrue(notifications.activeNotifications.isEmpty())
    assertTrue(isPlanned())
    watch.stop()
    assertFalse(isPlanned())
  }
}
