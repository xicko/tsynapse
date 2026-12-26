package expo.modules.tsynapsenative

import android.app.Application
import android.content.Context
import expo.modules.core.interfaces.ApplicationLifecycleListener
import expo.modules.core.interfaces.Package
import expo.modules.core.interfaces.ReactActivityLifecycleListener
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.transfers.ScreenWatch

class TsynapseNativePackage : Package {
  private val overlap = ScreenOverlap { application -> InterfaceRestart.of(application).onceTheOldScreenIsClosed() }

  override fun createApplicationLifecycleListeners(context: Context): List<ApplicationLifecycleListener> =
    listOf(ChannelCreator(), ScreenWatcher())

  override fun createReactActivityLifecycleListeners(activityContext: Context): List<ReactActivityLifecycleListener> =
    listOf(overlap)
}

private class ChannelCreator : ApplicationLifecycleListener {
  override fun onCreate(application: Application) = Channels.create(application)
}

private class ScreenWatcher : ApplicationLifecycleListener {
  override fun onCreate(application: Application) =
    application.registerActivityLifecycleCallbacks(
      ScreenWatch { isInFront -> Services.of(application).appIsInFront(isInFront) },
    )
}
