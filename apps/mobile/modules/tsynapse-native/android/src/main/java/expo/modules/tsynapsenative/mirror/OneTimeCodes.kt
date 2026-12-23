package expo.modules.tsynapsenative.mirror

import android.app.AppOpsManager
import android.content.Context
import android.os.Build
import android.os.Process
import expo.modules.tsynapsenative.wireless.RootAnswer
import expo.modules.tsynapsenative.wireless.RootShell

private const val SEES_CODES = "android:receive_sensitive_notifications"

private val allowScript =
  """
  echo started
  cmd appops set "${'$'}1" RECEIVE_SENSITIVE_NOTIFICATIONS allow
  """.trimIndent().toByteArray()

internal class OneTimeCodes(private val context: Context, private val root: RootShell) {
  val areHidden: Boolean
    get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.VANILLA_ICE_CREAM && !isAllowed()

  val rootCanHelp: Boolean
    get() = root.isAvailable

  suspend fun showWithRoot(): String = when (root.run(allowScript, listOf(context.packageName))) {
    RootAnswer.Refused -> "refused"
    RootAnswer.Silence -> "no-answer"
    is RootAnswer.Finished -> if (areHidden) "failed" else "done"
  }

  private fun isAllowed(): Boolean = try {
    val answers = context.getSystemService(AppOpsManager::class.java)
    val mode = answers?.checkOpNoThrow(SEES_CODES, Process.myUid(), context.packageName)
    mode == null || mode == AppOpsManager.MODE_ALLOWED
  } catch (_: IllegalArgumentException) {
    true
  }
}
