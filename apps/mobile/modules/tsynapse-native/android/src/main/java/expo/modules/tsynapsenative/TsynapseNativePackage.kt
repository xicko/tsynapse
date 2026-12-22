package expo.modules.tsynapsenative

import android.app.Application
import android.content.Context
import expo.modules.core.interfaces.ApplicationLifecycleListener
import expo.modules.core.interfaces.Package
import expo.modules.tsynapsenative.push.Channels

class TsynapseNativePackage : Package {
  override fun createApplicationLifecycleListeners(context: Context): List<ApplicationLifecycleListener> =
    listOf(ChannelCreator())
}

private class ChannelCreator : ApplicationLifecycleListener {
  override fun onCreate(application: Application) = Channels.create(application)
}
