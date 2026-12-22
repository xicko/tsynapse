package expo.modules.tsynapsenative

import android.app.Application
import android.content.Context
import android.os.Handler
import android.os.Looper
import com.facebook.react.ReactApplication
import expo.modules.core.interfaces.ApplicationLifecycleListener
import expo.modules.core.interfaces.Package
import expo.modules.tsynapsenative.push.Channels

class TsynapseNativePackage : Package {
  override fun createApplicationLifecycleListeners(context: Context): List<ApplicationLifecycleListener> =
    listOf(ChannelCreator(), OverlapWatcher())
}

private class ChannelCreator : ApplicationLifecycleListener {
  override fun onCreate(application: Application) = Channels.create(application)
}

private class OverlapWatcher : ApplicationLifecycleListener {
  override fun onCreate(application: Application) {
    val main = Handler(Looper.getMainLooper())
    val overlap = ScreenOverlap { main.post { reload(application) } }
    application.registerActivityLifecycleCallbacks(overlap)
  }

  private fun reload(application: Application) {
    logInfo("an old screen closed after a new one opened, so the interface starts again")
    (application as? ReactApplication)?.reactHost?.reload("a new screen opened before the old one closed")
  }
}
