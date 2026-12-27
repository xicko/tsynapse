package expo.modules.tsynapsenative.update

import android.os.SystemClock
import expo.modules.tsynapsenative.failures.AppFailures
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.forgetSetting
import expo.modules.tsynapsenative.storage.readSetting
import expo.modules.tsynapsenative.storage.saveSetting
import org.json.JSONObject
import java.util.concurrent.TimeUnit

private const val TRYING = "trying"
private const val LONGEST_TIME = 1_000_000_000L

internal data class Trial(val state: String, val triedBy: String?, val onScreenSeconds: Long, val neededSeconds: Long) {
  fun toMap(): Map<String, Any?> = mapOf(
    "state" to state,
    "triedBy" to triedBy,
    "onScreenSeconds" to onScreenSeconds.toDouble(),
    "neededSeconds" to neededSeconds.toDouble(),
  )
}

internal data class Turn(val goes: Boolean, val trial: Trial)

private data class TimeOnScreen(val millis: Long = 0, val untilFailure: Long = 0, val failedAt: Long = 0)

internal class AppTrials(
  private val hub: HubLink,
  private val database: ServiceDatabase,
  private val failures: AppFailures,
  private val now: () -> Long = System::currentTimeMillis,
  private val uptime: () -> Long = SystemClock::elapsedRealtime,
) {
  private var countsFrom: Long? = null

  @Volatile
  var isOnTrial = true
    private set

  @Synchronized
  fun appIsInFront(inFront: Boolean) {
    save(counted())
    countsFrom = if (inFront) uptime() else null
  }

  @Synchronized
  fun beginAnew() {
    database.writableDatabase.forgetSetting(SettingName.TIME_ON_SCREEN)
    countsFrom = countsFrom?.let { uptime() }
  }

  suspend fun tell(hubUrl: String, own: AppIdentity, follows: Boolean) {
    if (own.isTestBuild) {
      isOnTrial = false
      return
    }
    val answer = hub.reportRun(hubUrl, runOf(own, follows)) ?: return
    isOnTrial = trialIn(answer).state == TRYING
  }

  suspend fun ask(hubUrl: String, own: AppIdentity, versionCode: Long, isReady: Boolean): Turn? {
    val next = JSONObject().put("versionCode", versionCode).put("ready", isReady)
    val answer = hub.reportRun(hubUrl, runOf(own, follows = true).put("next", next)) ?: return null
    isOnTrial = false
    return Turn(answer.optBoolean("goes", true), trialIn(answer))
  }

  private fun trialIn(answer: JSONObject) = Trial(
    state = answer.optString("state"),
    triedBy = answer.optString("triedBy").ifBlank { null },
    onScreenSeconds = answer.optLong("onScreenSeconds"),
    neededSeconds = answer.optLong("neededSeconds"),
  )

  private fun runOf(own: AppIdentity, follows: Boolean): JSONObject {
    val failed = failures.since(own.cameAt)
    val lastFailure = failed.firstOrNull()?.at ?: 0
    return JSONObject()
      .put("versionCode", own.versionCode)
      .put("follows", follows)
      .put("knowsEnds", failures.knowsEnds)
      .put("onScreenSeconds", seconds(onScreenSince(lastFailure)))
      .put("quietSeconds", seconds(now() - maxOf(own.cameAt, lastFailure)))
      .put("badEnds", failed.size)
  }

  private fun seconds(millis: Long): Long = TimeUnit.MILLISECONDS.toSeconds(millis).coerceIn(0, LONGEST_TIME)

  @Synchronized
  private fun onScreenSince(lastFailure: Long): Long {
    var time = counted()
    if (time.failedAt != lastFailure) time = time.copy(untilFailure = time.millis, failedAt = lastFailure)
    save(time)
    countsFrom = countsFrom?.let { uptime() }
    return time.millis - time.untilFailure
  }

  private fun counted(): TimeOnScreen {
    val saved = database.readableDatabase.readSetting(SettingName.TIME_ON_SCREEN)?.split(' ')?.mapNotNull { it.toLongOrNull() }
    val time = if (saved?.size == 3) TimeOnScreen(saved[0], saved[1], saved[2]) else TimeOnScreen()
    return time.copy(millis = time.millis + (countsFrom?.let { uptime() - it } ?: 0))
  }

  private fun save(time: TimeOnScreen) = database.writableDatabase.saveSetting(
    SettingName.TIME_ON_SCREEN,
    "${time.millis} ${time.untilFailure} ${time.failedAt}",
  )
}
