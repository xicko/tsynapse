package expo.modules.tsynapsenative

import android.app.Application
import android.content.pm.ApplicationInfo
import android.os.StrictMode
import androidx.test.core.app.ApplicationProvider
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class SlowWorkInLogTest {
  private val application = ApplicationProvider.getApplicationContext<Application>()
  private val threadBefore = StrictMode.getThreadPolicy()
  private val processBefore = StrictMode.getVmPolicy()

  @Before
  fun beginWithoutRules() {
    StrictMode.setThreadPolicy(StrictMode.ThreadPolicy.LAX)
    StrictMode.setVmPolicy(StrictMode.VmPolicy.LAX)
  }

  @After
  fun putBack() {
    StrictMode.setThreadPolicy(threadBefore)
    StrictMode.setVmPolicy(processBefore)
  }

  @Test
  fun `a debug build looks for slow work and for what stays open`() {
    startApp(debuggable = true)

    assertNotEquals(StrictMode.ThreadPolicy.LAX.toString(), StrictMode.getThreadPolicy().toString())
    assertNotEquals(StrictMode.VmPolicy.LAX.toString(), StrictMode.getVmPolicy().toString())
  }

  @Test
  fun `a release build looks for nothing`() {
    startApp(debuggable = false)

    assertEquals(StrictMode.ThreadPolicy.LAX.toString(), StrictMode.getThreadPolicy().toString())
    assertEquals(StrictMode.VmPolicy.LAX.toString(), StrictMode.getVmPolicy().toString())
  }

  private fun startApp(debuggable: Boolean) {
    val flag = ApplicationInfo.FLAG_DEBUGGABLE
    val info = application.applicationInfo
    info.flags = if (debuggable) info.flags or flag else info.flags and flag.inv()
    TsynapseNativePackage().createApplicationLifecycleListeners(application).forEach { it.onCreate(application) }
  }
}
