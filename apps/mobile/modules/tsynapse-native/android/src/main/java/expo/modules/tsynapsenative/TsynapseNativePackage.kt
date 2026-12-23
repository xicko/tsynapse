package expo.modules.tsynapsenative

import android.app.Application
import android.content.Context
import android.os.Handler
import android.os.Looper
import com.facebook.react.ReactApplication
import expo.modules.core.interfaces.ApplicationLifecycleListener
import expo.modules.core.interfaces.Package
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.transfers.ScreenWatch

class TsynapseNativePackage : Package {
  override fun createApplicationLifecycleListeners(context: Context): List<ApplicationLifecycleListener> =
    listOf(ChannelCreator(), OverlapWatcher(), ScreenWatcher())
}

private class ChannelCreator : ApplicationLifecycleListener {
  override fun onCreate(application: Application) = Channels.create(application)
}

private class ScreenWatcher : ApplicationLifecycleListener {
  override fun onCreate(application: Application) =
    application.registerActivityLifecycleCallbacks(
      ScreenWatch { isInFront -> Services.of(application).transfers.appIsInFront(isInFront) }
    )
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
