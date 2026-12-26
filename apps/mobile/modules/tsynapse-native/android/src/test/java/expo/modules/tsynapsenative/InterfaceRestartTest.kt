package expo.modules.tsynapsenative

import android.os.Looper
import com.facebook.react.interfaces.TaskInterface
import expo.modules.tsynapsenative.testing.waitUntil
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

@RunWith(RobolectricTestRunner::class)
class InterfaceRestartTest {
  private class Reloading : TaskInterface<Void> {
    private val end = CountDownLatch(1)

    fun ends() = end.countDown()

    override fun waitForCompletion() = end.await()

    override fun waitForCompletion(duration: Long, timeUnit: TimeUnit): Boolean = end.await(duration, timeUnit)

    override fun getResult(): Void? = null

    override fun getError(): Exception? = null

    override fun isCompleted(): Boolean = end.count == 0L

    override fun isCancelled(): Boolean = false

    override fun isFaulted(): Boolean = false
  }

  private val reloading = Reloading()
  private val steps = mutableListOf<String>()
  private val appStarts = AtomicInteger()

  @Volatile
  private var isRunning = true

  private val restart = InterfaceRestart(
    reload = {
      steps += "reload"
      reloading
    },
    isRunning = { isRunning },
    startAppAgain = { appStarts.incrementAndGet() },
  )

  private fun begin() {
    restart.onceTheOldScreenIsClosed()
    shadowOf(Looper.getMainLooper()).idle()
  }

  private fun settle() = Thread.sleep(200)

  @Test
  fun `the old screen is put away before the interface starts again`() {
    restart.onceTheOldScreenIsClosed()
    steps += "the old screen is put away"
    shadowOf(Looper.getMainLooper()).idle()
    assertEquals(listOf("the old screen is put away", "reload"), steps)
  }

  @Test
  fun `the app starts again when the interface did not`() {
    isRunning = false
    begin()
    settle()
    assertEquals("nothing is known before the end", 0, appStarts.get())
    reloading.ends()
    waitUntil("the app starts again") { appStarts.get() == 1 }
  }

  @Test
  fun `an interface that runs again is left alone`() {
    begin()
    reloading.ends()
    settle()
    assertEquals(0, appStarts.get())
  }
}
