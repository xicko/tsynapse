package expo.modules.tsynapsenative

import android.app.Application
import androidx.test.core.app.ApplicationProvider
import com.facebook.react.modules.network.OkHttpClientProvider
import expo.modules.tsynapsenative.testing.waitUntil
import okhttp3.Request
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.io.File

private const val MESSAGE = "see you at eight"

@RunWith(RobolectricTestRunner::class)
class HttpOfTheAppTest {
  private val application = ApplicationProvider.getApplicationContext<Application>()
  private val hub = MockWebServer()

  @After
  fun close() {
    OkHttpClientProvider.setOkHttpClientFactory(null)
    hub.shutdown()
  }

  @Test
  fun `an answer of the hub is not left on the disk`() {
    startApp()
    hub.enqueue(MockResponse().setBody(MESSAGE))

    assertEquals(MESSAGE, ask())

    assertEquals(emptyList<File>(), filesWithTheMessage())
  }

  @Test
  fun `what an older version left there is deleted`() {
    val folder = File(application.cacheDir, "http-cache").apply { mkdirs() }
    File(folder, "answer.1").writeText(MESSAGE)

    startApp()

    waitUntil("the old answers are deleted") { !folder.exists() }
  }

  private fun startApp() = TsynapseNativePackage().createApplicationLifecycleListeners(application).forEach {
    it.onCreate(application)
  }

  private fun ask(): String? {
    val request = Request.Builder().url(hub.url("/v1/messages")).build()
    return OkHttpClientProvider.createClient(application).newCall(request).execute().use { it.body?.string() }
  }

  private fun filesWithTheMessage() =
    application.cacheDir.walk().filter { it.isFile && MESSAGE in it.readText() }.toList()
}
