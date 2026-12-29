package expo.modules.tsynapsenative.device

import android.app.usage.StorageStatsManager
import android.content.Context
import android.os.SystemClock
import android.os.storage.StorageManager
import expo.modules.tsynapsenative.logFailure
import org.json.JSONObject
import java.io.IOException
import java.util.concurrent.TimeUnit

internal data class PhoneState(
  val freeBytes: Long,
  val totalBytes: Long,
  val uptimeSeconds: Long,
) {
  fun toJson(): String = JSONObject()
    .put("freeBytes", freeBytes)
    .put("totalBytes", totalBytes)
    .put("uptimeSeconds", uptimeSeconds)
    .toString()

  companion object {
    fun read(context: Context): PhoneState? {
      val storage = context.getSystemService(StorageStatsManager::class.java) ?: return null
      return try {
        PhoneState(
          freeBytes = storage.getFreeBytes(StorageManager.UUID_DEFAULT),
          totalBytes = storage.getTotalBytes(StorageManager.UUID_DEFAULT),
          uptimeSeconds = TimeUnit.MILLISECONDS.toSeconds(SystemClock.elapsedRealtime()),
        )
      } catch (failure: IOException) {
        logFailure("reading the storage", failure)
        null
      }
    }
  }
}
