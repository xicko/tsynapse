package expo.modules.tsynapsenative.update

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import java.util.concurrent.TimeUnit

private val quietTime = TimeUnit.DAYS.toMillis(1)

internal data class Failed(val step: Step, val detail: String?)

internal class UpdateMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  var isByItself: Boolean
    get() = read(SettingName.UPDATES_BY_ITSELF)?.toBooleanStrictOrNull() ?: true
    set(enabled) = write(SettingName.UPDATES_BY_ITSELF, enabled.toString())

  var wasPressed: Boolean
    get() = read(SettingName.UPDATE_PRESSED) != null
    set(pressed) = if (pressed) write(SettingName.UPDATE_PRESSED, "true") else forget(SettingName.UPDATE_PRESSED)

  fun rememberFailure(sha256: String, step: Step, detail: String?) =
    write(SettingName.UPDATE_FAILED, "${now()} $sha256 ${step.value} ${detail.orEmpty()}")

  fun recentFailure(sha256: String): Failed? {
    val (at, failed, step, detail) = read(SettingName.UPDATE_FAILED)?.split(' ', limit = 4) ?: return null
    if (failed != sha256 || !isRecent(at)) return null
    return Step.entries.find { it.value == step }?.let { Failed(it, detail.ifBlank { null }) }
  }

  fun rememberAsked(sha256: String) = write(SettingName.UPDATE_ASKED, "${now()} $sha256")

  fun askedRecently(sha256: String): Boolean {
    val (at, asked) = read(SettingName.UPDATE_ASKED)?.split(' ', limit = 2) ?: return false
    return asked == sha256 && isRecent(at)
  }

  fun forgetAsked() = forget(SettingName.UPDATE_ASKED)

  fun forgetAll() = listOf(SettingName.UPDATE_FAILED, SettingName.UPDATE_ASKED, SettingName.UPDATE_PRESSED).forEach(::forget)

  private fun isRecent(at: String): Boolean = now() - (at.toLongOrNull() ?: 0) in 0..<quietTime

  private fun read(name: String): String? = database.readableDatabase.readSetting(name)

  private fun write(name: String, value: String) = database.writableDatabase.saveSetting(name, value)

  private fun forget(name: String) = database.writableDatabase.forgetSetting(name)
}
