package expo.modules.tsynapsenative

import android.app.Application
import com.facebook.react.modules.network.OkHttpClientProvider
import expo.modules.core.interfaces.ApplicationLifecycleListener
import java.io.File
import kotlin.concurrent.thread

private const val FOLDER_OF_REACT_NATIVE = "http-cache"

internal class NoHttpCache : ApplicationLifecycleListener {
  override fun onCreate(application: Application) {
    OkHttpClientProvider.setOkHttpClientFactory { OkHttpClientProvider.createClientBuilder().build() }
    thread(name = FOLDER_OF_REACT_NATIVE) { File(application.cacheDir, FOLDER_OF_REACT_NATIVE).deleteRecursively() }
  }
}
