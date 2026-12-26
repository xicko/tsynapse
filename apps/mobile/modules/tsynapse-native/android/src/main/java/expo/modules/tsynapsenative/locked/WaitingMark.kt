package expo.modules.tsynapsenative.locked

import android.content.Context
import android.provider.Settings
import expo.modules.tsynapsenative.logFailure
import java.io.File
import java.io.IOException

internal class WaitingMark(private val context: Context) {
  private val folder by lazy { context.createDeviceProtectedStorageContext().noBackupFilesDir }
  private val waitsUntil by lazy { File(folder, "something-waits-until") }
  private val rangInStart by lazy { File(folder, "rang-in-start") }

  @Volatile
  private var written: Long? = null

  fun somethingWaits(now: Long): Boolean = (read(waitsUntil) ?: 0) > now

  fun setWaitsUntil(moment: Long) {
    if (moment != written && write(waitsUntil, moment)) written = moment
  }

  fun ringsForTheFirstTime(): Boolean {
    val start = Settings.Global.getInt(context.contentResolver, Settings.Global.BOOT_COUNT, 0).toLong()
    return read(rangInStart) != start && write(rangInStart, start)
  }

  private fun read(file: File): Long? = try {
    file.readText().toLongOrNull()
  } catch (_: IOException) {
    null
  }

  private fun write(file: File, number: Long): Boolean = try {
    file.writeText(number.toString())
    true
  } catch (failure: IOException) {
    logFailure("marking that something waits", failure)
    false
  }
}
