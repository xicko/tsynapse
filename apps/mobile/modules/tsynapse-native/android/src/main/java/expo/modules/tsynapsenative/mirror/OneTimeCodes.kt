package expo.modules.tsynapsenative.mirror

import android.app.AppOpsManager
import android.content.Context
import android.os.Build
import android.os.Process
import android.telephony.TelephonyManager

private const val SEES_CODES = "android:receive_sensitive_notifications"

private val withCard = setOf(
  TelephonyManager.SIM_STATE_READY,
  TelephonyManager.SIM_STATE_PIN_REQUIRED,
  TelephonyManager.SIM_STATE_PUK_REQUIRED,
)

internal class OneTimeCodes(private val context: Context, private val areWanted: () -> Boolean = { true }) {
  val canBeHidden = Build.VERSION.SDK_INT >= Build.VERSION_CODES.VANILLA_ICE_CREAM

  val areHidden: Boolean
    get() = canBeHidden && !isAllowed()

  val areMissed: Boolean
    get() = areHidden && areWanted() && hasSimCard()

  private fun hasSimCard(): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.R) return false
    val phone = context.getSystemService(TelephonyManager::class.java) ?: return false
    return (0 until phone.activeModemCount).any { phone.getSimState(it) in withCard }
  }

  private fun isAllowed(): Boolean = try {
    val answers = context.getSystemService(AppOpsManager::class.java)
    val mode = answers?.checkOpNoThrow(SEES_CODES, Process.myUid(), context.packageName)
    mode == null || mode == AppOpsManager.MODE_ALLOWED
  } catch (_: IllegalArgumentException) {
    true
  }
}
