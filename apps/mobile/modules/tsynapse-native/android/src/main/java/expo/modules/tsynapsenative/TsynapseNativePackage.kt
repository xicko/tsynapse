package expo.modules.tsynapsenative

import android.app.Activity
import android.app.Application
import android.content.Context
import android.content.res.Configuration
import android.os.LocaleList
import androidx.core.os.UserManagerCompat
import expo.modules.core.interfaces.ApplicationLifecycleListener
import expo.modules.core.interfaces.Package
import expo.modules.core.interfaces.ReactActivityHandler
import expo.modules.core.interfaces.ReactActivityLifecycleListener
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.shelves.MissedPictures
import expo.modules.tsynapsenative.transfers.ScreenWatch
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

class TsynapseNativePackage : Package {
  private val overlap = ScreenOverlap { application -> InterfaceRestart.of(application).onceTheOldScreenIsClosed() }

  override fun createApplicationLifecycleListeners(context: Context): List<ApplicationLifecycleListener> =
    listOf(SlowWorkInLog(), TextsOfTheSystem(), ScreenWatcher(), HttpOfTheApp(), MissedPictures())

  override fun createReactActivityLifecycleListeners(activityContext: Context): List<ReactActivityLifecycleListener> =
    listOf(overlap)

  override fun createReactActivityHandlers(activityContext: Context): List<ReactActivityHandler> =
    listOfNotNull((activityContext as? Activity)?.let(::SliderKeys))
}

private class TextsOfTheSystem : ApplicationLifecycleListener {
  private lateinit var application: Application
  private lateinit var languages: LocaleList

  override fun onCreate(application: Application) {
    this.application = application
    languages = application.resources.configuration.locales
    Channels.create(application)
  }

  override fun onConfigurationChanged(newConfig: Configuration) {
    if (newConfig.locales == languages) return
    languages = newConfig.locales
    Channels.create(application)
    if (UserManagerCompat.isUserUnlocked(application)) Services.of(application).languageChanged()
  }
}

private class ScreenWatcher : ApplicationLifecycleListener {
  private val besideTheScreen = CoroutineScope(Dispatchers.IO.limitedParallelism(1))

  override fun onCreate(application: Application) {
    application.registerActivityLifecycleCallbacks(PageInFront)
    application.registerActivityLifecycleCallbacks(
      ScreenWatch { isInFront ->
        besideTheScreen.launch { Services.of(application).appIsInFront(isInFront) }
      },
    )
  }
}
