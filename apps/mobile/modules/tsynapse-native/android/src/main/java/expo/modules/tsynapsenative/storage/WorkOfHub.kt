package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.SettingName.ANSWERS_ASIDE
import expo.modules.tsynapsenative.storage.SettingName.BUBBLE_ANSWERS
import expo.modules.tsynapsenative.storage.SettingName.HUB_ID
import expo.modules.tsynapsenative.storage.SettingName.HUB_URL_BEFORE
import expo.modules.tsynapsenative.storage.SettingName.QUEUE_OF_HUB
import org.json.JSONException
import org.json.JSONObject

internal fun SQLiteDatabase.setWorkAside(hubUrl: String?) {
  if (queueWaitsForHubId || hubUrl == null || readSetting(HUB_ID) == null) return
  saveSetting(HUB_URL_BEFORE, hubUrl)
  readSetting(BUBBLE_ANSWERS)?.let { saveSetting(ANSWERS_ASIDE, it) }
}

internal fun SQLiteDatabase.giveWorkTo(hubId: String?, hubUrl: String): Boolean {
  if (!queueWaitsForHubId) return false
  val isTheSame = readSetting(QUEUE_OF_HUB) == hubId
  if (isTheSame) {
    readSetting(HUB_URL_BEFORE)?.let { before ->
      update("transfers", ContentValues(1).apply { put("hub_url", hubUrl) }, "hub_url = ?", arrayOf(before))
    }
    readSetting(ANSWERS_ASIDE)?.let { saveSetting(BUBBLE_ANSWERS, joined(it, readSetting(BUBBLE_ANSWERS) ?: "{}")) }
  }
  forgetSetting(HUB_URL_BEFORE)
  forgetSetting(ANSWERS_ASIDE)
  return isTheSame
}

private fun joined(aside: String, typedSince: String): String = try {
  val all = JSONObject(aside)
  val since = JSONObject(typedSince)
  since.keys().forEach { all.put(it, since.get(it)) }
  all.toString()
} catch (failure: JSONException) {
  logFailure("joining the answers that are not sent", failure)
  typedSince
}
