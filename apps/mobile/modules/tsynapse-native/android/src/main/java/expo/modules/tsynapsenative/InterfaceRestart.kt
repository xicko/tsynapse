package expo.modules.tsynapsenative

import android.app.Application
import android.content.Intent
import android.os.Handler
import android.os.Looper
import android.os.Process
import com.facebook.react.ReactApplication
import com.facebook.react.interfaces.TaskInterface
import kotlin.concurrent.thread

internal class InterfaceRestart(
  private val reload: () -> TaskInterface<Void>?,
  private val isRunning: () -> Boolean,
  private val startAppAgain: () -> Unit,
) {
  private val main = Handler(Looper.getMainLooper())

  fun onceTheOldScreenIsClosed() {
    main.post {
      logInfo("an old screen closed after a new one opened, so the interface starts again")
      reload()?.let(::watch)
    }
  }

  private fun watch(reloading: TaskInterface<Void>) = thread(name = "interface-restart") {
    reloading.waitForCompletion()
    if (!isRunning()) {
      logInfo("the interface did not start again, so the whole app does")
      startAppAgain()
    }
  }

  companion object {
    fun of(application: Application): InterfaceRestart {
      val host = (application as? ReactApplication)?.reactHost
      return InterfaceRestart(
        reload = { host?.reload("a new screen opened before the old one closed") },
        isRunning = { host?.currentReactContext != null },
        startAppAgain = { startAgain(application) },
      )
    }

    private fun startAgain(application: Application) {
      val firstScreen = application.packageManager.getLaunchIntentForPackage(application.packageName)?.component
      if (firstScreen != null) application.startActivity(Intent.makeRestartActivityTask(firstScreen))
      Process.killProcess(Process.myPid())
    }
  }
}
