package expo.modules.tsynapsenative.mirror

import android.content.pm.PackageManager
import expo.modules.tsynapsenative.storage.Outbox
import java.util.concurrent.TimeUnit

private val rememberedFor = TimeUnit.DAYS.toMillis(30)

internal class MirrorState(
  private val outbox: Outbox,
  private val packages: PackageManager,
  private val codes: OneTimeCodes,
  private val now: () -> Long = System::currentTimeMillis,
) {
  fun toMap(): Map<String, Any?> = mapOf(
    "waitingNotifications" to outbox.size,
    "waitingSince" to outbox.waitingSince,
    "leftOut" to outbox.leftOut.filter { now() - it.lastAt <= rememberedFor }.map {
      mapOf(
        "appName" to packages.nameOf(it.appId).ifEmpty { it.appId },
        "count" to it.count,
        "firstAt" to it.firstAt,
        "lastAt" to it.lastAt,
      )
    },
    "oneTimeCodesHidden" to codes.areHidden,
    "missesOneTimeCodes" to codes.areMissed,
  )
}

internal fun PackageManager.nameOf(packageName: String): String = try {
  getApplicationLabel(getApplicationInfo(packageName, 0)).toString()
} catch (_: PackageManager.NameNotFoundException) {
  ""
}
