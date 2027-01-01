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

internal data class Failed(val step: UpdateStep, val detail: String?)

internal class UpdateMemory(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  var isByItself: Boolean
    get() = database.readSetting(SettingName.UPDATES_BY_ITSELF)?.toBooleanStrictOrNull() ?: true
    set(enabled) = database.saveSetting(SettingName.UPDATES_BY_ITSELF, enabled.toString())

  var wasPressed: Boolean
    get() = has(SettingName.UPDATE_PRESSED)
    set(pressed) = mark(SettingName.UPDATE_PRESSED, pressed)

  var comesBack: Boolean
    get() = has(SettingName.UPDATE_COMES_BACK)
    set(inFront) = mark(SettingName.UPDATE_COMES_BACK, inFront)

  val wasTold: Boolean
    get() = has(SettingName.UPDATE_TOLD)

  val lastTook: Long?
    get() = database.readSetting(SettingName.UPDATE_TOOK)?.toLongOrNull()

  fun rememberFailure(sha256: String, step: UpdateStep, detail: String?) =
    database.saveSetting(SettingName.UPDATE_FAILED, "${now()} $sha256 ${step.value} ${detail.orEmpty()}")

  fun recentFailure(sha256: String): Failed? {
    val (at, failed, step, detail) = database.readSetting(SettingName.UPDATE_FAILED)?.split(' ', limit = 4) ?: return null
    if (failed != sha256 || !isRecent(at)) return null
    return UpdateStep.entries.find { it.value == step }?.let { Failed(it, detail.ifBlank { null }) }
  }

  fun rememberAsked(sha256: String) = note(SettingName.UPDATE_ASKED, sha256)

  fun askedRecently(sha256: String): Boolean = sinceNoted(SettingName.UPDATE_ASKED, sha256) != null

  fun forgetAsked() = database.forgetSetting(SettingName.UPDATE_ASKED)

  fun putOff(sha256: String) = note(SettingName.UPDATE_PUT_OFF, sha256)

  fun isPutOff(sha256: String): Boolean = sinceNoted(SettingName.UPDATE_PUT_OFF, sha256) != null

  fun putOffAt(sha256: String): Long? = sinceNoted(SettingName.UPDATE_PUT_OFF, sha256)?.let { now() - it }

  fun forgetPutOff() = database.forgetSetting(SettingName.UPDATE_PUT_OFF)

  fun rememberTold(sha256: String) = note(SettingName.UPDATE_TOLD, sha256)

  fun forgetTold() = database.forgetSetting(SettingName.UPDATE_TOLD)

  fun toldAgo(sha256: String): Long? = sinceNoted(SettingName.UPDATE_TOLD, sha256)

  fun installBegins() = database.saveSetting(SettingName.UPDATE_BEGAN, now().toString())

  fun installEnded() {
    val took = now() - (database.readSetting(SettingName.UPDATE_BEGAN)?.toLongOrNull() ?: return)
    if (took in 0..<longestInstall) database.saveSetting(SettingName.UPDATE_TOOK, took.toString())
  }

  fun forgetAll() = aboutOneRelease.forEach(database::forgetSetting)

  fun forgetAnswers() = answers.forEach(database::forgetSetting)

  fun isNewEnd(at: Long): Boolean {
    if (database.readSetting(SettingName.UPDATE_AFTER_END) == at.toString()) return false
    database.saveSetting(SettingName.UPDATE_AFTER_END, at.toString())
    return true
  }

  private fun note(name: String, sha256: String) = database.saveSetting(name, "${now()} $sha256")

  private fun sinceNoted(name: String, sha256: String): Long? {
    val (at, noted) = database.readSetting(name)?.split(' ', limit = 2) ?: return null
    return if (noted == sha256 && isRecent(at)) now() - at.toLong() else null
  }

  private fun isRecent(at: String): Boolean = now() - (at.toLongOrNull() ?: 0) in 0..<quietTime

  private fun has(name: String): Boolean = database.readSetting(name) != null

  private fun mark(name: String, on: Boolean) = database.saveSetting(name, if (on) "true" else null)
}
