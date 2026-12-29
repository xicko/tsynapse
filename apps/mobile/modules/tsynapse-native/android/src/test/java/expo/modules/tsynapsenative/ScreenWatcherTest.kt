package expo.modules.tsynapsenative

import android.app.Activity
import android.app.Application
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.After
import org.junit.Assert.assertFalse
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

private const val LONGEST_WAIT = 10L

@RunWith(RobolectricTestRunner::class)
class ScreenWatcherTest {
  private val test = TestServices()
  private val services = test.current

  @Before
  fun startApp() {
    val application = context as Application
    TsynapseNativePackage().createApplicationLifecycleListeners(application).forEach { it.onCreate(application) }
  }

  @After
  fun close() = test.close()

  @Test
  fun `the screen does not wait for the services`() {
    val isHeld = CountDownLatch(1)
    val screenIsThere = CountDownLatch(1)
    var gaveUp = false
    val holder = thread {
      synchronized(services.use) {
        isHeld.countDown()
        gaveUp = !screenIsThere.await(LONGEST_WAIT, TimeUnit.SECONDS)
      }
    }
    isHeld.await()
    Robolectric.buildActivity(Activity::class.java).create().start()
    screenIsThere.countDown()
    holder.join()
    assertFalse(gaveUp)
    waitUntil("the services know that the app is in front") { services.rest.isInFront }
  }

  @Test
  fun `the services hear that the app comes and goes`() {
    val screen = Robolectric.buildActivity(Activity::class.java).create().start()
    waitUntil("the services know that the app is in front") { services.rest.isInFront }
    screen.stop()
    waitUntil("the services know that the app was left") { !services.rest.isInFront }
  }
}
