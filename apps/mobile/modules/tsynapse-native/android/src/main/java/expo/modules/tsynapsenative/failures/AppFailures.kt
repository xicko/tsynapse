package expo.modules.tsynapsenative.failures

import android.app.ApplicationExitInfo
import android.content.Context
import android.os.Build
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import expo.modules.tsynapsenative.tryTo

private const val PAGES_REMEMBERED = 5

internal enum class FailureKind(val value: String, val endedTheApp: Boolean = true) {
  CRASH("crash"),
  NATIVE_CRASH("native-crash"),
  NO_ANSWER("no-answer"),
  FAILED_START("failed-start"),
  PAGE("page", endedTheApp = false),
}

internal data class AppFailure(val at: Long, val kind: FailureKind)

internal class AppFailures(
  private val context: Context,
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  val knowsEnds: Boolean
    get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.R

  fun since(moment: Long): List<AppFailure> =
    (ends() + failedPages()).filter { it.at >= moment }.sortedByDescending { it.at }

  fun lately(millis: Long): List<AppFailure> = since(now() - millis)

  @Synchronized
  fun pageFailed() = tryTo("remembering the page that failed") {
    val moments = (failedPages().map { it.at } + now()).takeLast(PAGES_REMEMBERED)
    database.writableDatabase.saveSetting(SettingName.PAGE_FAILED, moments.joinToString(" "))
  }

  private fun failedPages(): List<AppFailure> =
    database.readableDatabase.readSetting(SettingName.PAGE_FAILED).orEmpty().split(' ')
      .mapNotNull { it.toLongOrNull() }.map { AppFailure(it, FailureKind.PAGE) }

  private fun ends(): List<AppFailure> {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return emptyList()
    return pastExits(context).mapNotNull { exit -> kindOf(exit)?.let { AppFailure(exit.timestamp, it) } }
  }

  @RequiresApi(Build.VERSION_CODES.R)
  private fun kindOf(exit: ApplicationExitInfo): FailureKind? = when (exit.reason) {
    ApplicationExitInfo.REASON_CRASH -> FailureKind.CRASH
    ApplicationExitInfo.REASON_CRASH_NATIVE -> FailureKind.NATIVE_CRASH
    ApplicationExitInfo.REASON_ANR -> FailureKind.NO_ANSWER
    ApplicationExitInfo.REASON_INITIALIZATION_FAILURE -> FailureKind.FAILED_START
    else -> null
  }
}
