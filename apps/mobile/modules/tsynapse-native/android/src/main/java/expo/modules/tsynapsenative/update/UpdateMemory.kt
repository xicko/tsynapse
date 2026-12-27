package expo.modules.tsynapsenative.update

import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import java.util.concurrent.TimeUnit

private val quietTime = TimeUnit.DAYS.toMillis(1)
private val longestInstall = TimeUnit.HOURS.toMillis(1)
private val aboutOneRelease = listOf(
  SettingName.UPDATE_FAILED,
  SettingName.UPDATE_ASKED,
  SettingName.UPDATE_PRESSED,
  SettingName.UPDATE_PUT_OFF,
  SettingName.UPDATE_TOLD,
  SettingName.UPDATE_COMES_BACK,
  SettingName.UPDATE_BEGAN,
)

private val answers = listOf(
  SettingName.UPDATE_FAILED,
  SettingName.UPDATE_ASKED,
  SettingName.UPDATE_PUT_OFF,
  SettingName.UPDATE_TOLD,
)

internal data class Failed(val step: Step, val detail: String?)

internal class UpdateMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  var isByItself: Boolean
    get() = read(SettingName.UPDATES_BY_ITSELF)?.toBooleanStrictOrNull() ?: true
    set(enabled) = write(SettingName.UPDATES_BY_ITSELF, enabled.toString())

  var wasPressed: Boolean
    get() = has(SettingName.UPDATE_PRESSED)
    set(pressed) = mark(SettingName.UPDATE_PRESSED, pressed)

  var comesBack: Boolean
    get() = has(SettingName.UPDATE_COMES_BACK)
    set(inFront) = mark(SettingName.UPDATE_COMES_BACK, inFront)

  val wasTold: Boolean
    get() = has(SettingName.UPDATE_TOLD)

  val lastTook: Long?
    get() = read(SettingName.UPDATE_TOOK)?.toLongOrNull()

  fun rememberFailure(sha256: String, step: Step, detail: String?) =
    write(SettingName.UPDATE_FAILED, "${now()} $sha256 ${step.value} ${detail.orEmpty()}")

  fun recentFailure(sha256: String): Failed? {
    val (at, failed, step, detail) = read(SettingName.UPDATE_FAILED)?.split(' ', limit = 4) ?: return null
    if (failed != sha256 || !isRecent(at)) return null
    return Step.entries.find { it.value == step }?.let { Failed(it, detail.ifBlank { null }) }
  }

  fun rememberAsked(sha256: String) = note(SettingName.UPDATE_ASKED, sha256)

  fun askedRecently(sha256: String): Boolean = sinceNoted(SettingName.UPDATE_ASKED, sha256) != null

  fun forgetAsked() = forget(SettingName.UPDATE_ASKED)

  fun putOff(sha256: String) = note(SettingName.UPDATE_PUT_OFF, sha256)

  fun isPutOff(sha256: String): Boolean = sinceNoted(SettingName.UPDATE_PUT_OFF, sha256) != null

  fun forgetPutOff() = forget(SettingName.UPDATE_PUT_OFF)

  fun rememberTold(sha256: String) = note(SettingName.UPDATE_TOLD, sha256)

  fun forgetTold() = forget(SettingName.UPDATE_TOLD)

  fun toldAgo(sha256: String): Long? = sinceNoted(SettingName.UPDATE_TOLD, sha256)

  fun installBegins() = write(SettingName.UPDATE_BEGAN, now().toString())

  fun installEnded() {
    val took = now() - (read(SettingName.UPDATE_BEGAN)?.toLongOrNull() ?: return)
    if (took in 0..<longestInstall) write(SettingName.UPDATE_TOOK, took.toString())
  }

  fun forgetAll() = aboutOneRelease.forEach(::forget)

  fun forgetAnswers() = answers.forEach(::forget)

  fun isNewEnd(at: Long): Boolean {
    if (read(SettingName.UPDATE_AFTER_END) == at.toString()) return false
    write(SettingName.UPDATE_AFTER_END, at.toString())
    return true
  }

  private fun note(name: String, sha256: String) = write(name, "${now()} $sha256")

  private fun sinceNoted(name: String, sha256: String): Long? {
    val (at, noted) = read(name)?.split(' ', limit = 2) ?: return null
    return if (noted == sha256 && isRecent(at)) now() - at.toLong() else null
  }

  private fun isRecent(at: String): Boolean = now() - (at.toLongOrNull() ?: 0) in 0..<quietTime

  private fun has(name: String): Boolean = read(name) != null

  private fun mark(name: String, on: Boolean) = if (on) write(name, "true") else forget(name)

  private fun read(name: String): String? = database.readableDatabase.readSetting(name)

  private fun write(name: String, value: String) = database.writableDatabase.saveSetting(name, value)

  private fun forget(name: String) = database.writableDatabase.forgetSetting(name)
}
