package expo.modules.tsynapsenative.shelves

import android.app.Application
import androidx.core.os.UserManagerCompat
import expo.modules.core.interfaces.ApplicationLifecycleListener
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.logFailure
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

internal suspend fun Services.lookForPictures() {
  screenshots.look()
  cameraPhotos.look()
}

internal class MissedPictures : ApplicationLifecycleListener {
  override fun onCreate(application: Application) {
    if (!UserManagerCompat.isUserUnlocked(application)) return
    CoroutineScope(Dispatchers.IO).launch {
      try {
        Services.of(application).lookForPictures()
      } catch (failure: RuntimeException) {
        logFailure("looking for missed pictures", failure)
      }
    }
  }
}
