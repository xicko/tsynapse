package expo.modules.tsynapsenative.update

import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInstaller
import android.content.pm.PackageInstaller.SessionParams
import android.content.pm.PackageManager
import android.os.Build
import expo.modules.tsynapsenative.logFailure
import java.io.File
import java.io.IOException

private const val APK = "tsynapse.apk"

internal interface Installer {
  val isAllowed: Boolean

  suspend fun install(apk: File, offer: OfferedApp, isAwaited: Boolean): Answer?
}

internal class AppInstaller(private val context: Context) : Installer {
  private val sessions: PackageInstaller
    get() = context.packageManager.packageInstaller

  override val isAllowed: Boolean
    get() = Build.VERSION.SDK_INT < Build.VERSION_CODES.O || context.packageManager.canRequestPackageInstalls()

  override suspend fun install(apk: File, offer: OfferedApp, isAwaited: Boolean): Answer? {
    abandonEarlier()
    val id = sessions.createSession(sessionFor(context.packageName, offer.size, isAwaited))
    try {
      sessions.openSession(id).use { session ->
        session.openWrite(APK, 0, apk.length()).use { target ->
          apk.inputStream().use { it.copyTo(target) }
          session.fsync(target)
        }
        session.commit(answerTo(id, offer).intentSender)
      }
    } catch (failure: IOException) {
      abandon(id)
      throw failure
    }
    return null
  }

  private fun answerTo(id: Int, offer: OfferedApp): PendingIntent {
    val intent = InstallAnswer.intent(context, offer)
    val mutable = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) PendingIntent.FLAG_MUTABLE else 0
    return PendingIntent.getBroadcast(context, id, intent, PendingIntent.FLAG_UPDATE_CURRENT or mutable)
  }

  private fun abandonEarlier() = sessions.mySessions.forEach { abandon(it.sessionId) }

  private fun abandon(id: Int) = try {
    sessions.abandonSession(id)
  } catch (failure: RuntimeException) {
    logFailure("dropping an earlier install", failure)
  }
}

internal fun sessionFor(packageName: String, size: Long, isAwaited: Boolean) =
  SessionParams(SessionParams.MODE_FULL_INSTALL).apply {
    setAppPackageName(packageName)
    setSize(size)
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
      setRequireUserAction(SessionParams.USER_ACTION_NOT_REQUIRED)
      if (isAwaited) setInstallScenario(PackageManager.INSTALL_SCENARIO_FAST)
    }
  }

internal fun confirmationIn(intent: Intent): Intent? =
  if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
    intent.getParcelableExtra(Intent.EXTRA_INTENT, Intent::class.java)
  } else {
    intent.getParcelableExtra(Intent.EXTRA_INTENT)
  }
