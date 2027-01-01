package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase

internal object SettingName {
  const val HUB_URL = "hub-url"
  const val DEVICE_ID = "device-id"
  const val ON_TAILNET = "hub-on-tailnet"
  const val ANNOUNCED_CONNECTION = "announced-connection"
  const val CONNECTION_SERVICE = "connection-service"
  const val CONNECTION_NOTICES = "connection-notices"
  const val TAILNET_LEFT_OFF = "tailnet-left-off"
  const val RESCUE = "tailscale-rescue"
  const val PUSH_SENT = "push-token-sent"
  const val PUSH_SEAL = "push-seal"
  const val PUSH_OUTDATED = "push-token-outdated"
  const val OPENED_MESSAGES = "opened-messages"
  const val OPENED_SHARE = "opened-share"
  const val ADB_PORT = "adb-port"
  const val QUEUE_ID = "queue-id"
  const val MIRRORS_SINCE = "mirrors-since"
  const val REPORT_SENT = "report-sent"
  const val FACTS_SENT = "facts-sent"
  const val WAKE_TILE = "wake-tile"
  const val COMMAND_TILE = "command-tile"
  const val SEND_TILE = "send-tile"
  const val TAKES_COPIES = "takes-copies"
  const val SENDS_COPIES = "sends-copies"
  const val ANSWERS_FROM_ELSEWHERE = "answers-from-elsewhere"
  const val TELLS_USE = "tells-use"
  const val LAST_ARRIVAL = "last-arrival"
  const val TOLD_ARRIVALS = "told-arrivals"
  const val TRUSTED_APPS = "trusted-apps"
  const val WIDGET_DEVICES = "widget-devices"
  const val WIDGET_AGENTS = "widget-agents"
  const val WIDGET_REQUESTS = "widget-requests"
  const val WIDGET_COMMANDS = "widget-commands"
  const val WIDGET_CHOICES = "widget-choices"
  const val WORK_PUT_AWAY = "work-put-away"
  const val LARGE_FILES_OVER_MOBILE_DATA = "large-files-over-mobile-data"
  const val LAST_MESSAGE = "last-message"
  const val MESSAGES_LOST = "messages-lost"
  const val TOOK_BACK = "took-back"
  const val LAST_STOP = "last-stop"
  const val TOLD_GROUPS = "told-groups"
  const val TOLD_WAITING = "told-waiting"
  const val FETCHES_FILES = "fetches-files"
  const val TAKEN_FILES = "taken-files"
  const val DECLINED_FILES = "declined-files"
  const val SHARE_TARGETS = "share-targets"
  const val UPDATES_BY_ITSELF = "updates-by-itself"
  const val UPDATE_FAILED = "update-failed"
  const val UPDATE_ASKED = "update-asked"
  const val UPDATE_PRESSED = "update-pressed"
  const val UPDATE_PUT_OFF = "update-put-off"
  const val UPDATE_TOLD = "update-told"
  const val UPDATE_COMES_BACK = "update-comes-back"
  const val UPDATE_BEGAN = "update-began"
  const val UPDATE_TOOK = "update-took"
  const val UPDATE_AFTER_END = "update-after-end"
  const val PAGE_FAILED = "page-failed"
  const val TIME_ON_SCREEN = "time-on-screen"
  const val ROOT_USE = "root-use"
  const val ROOT_CODES = "root-codes"
  const val ROOT_DATA_RULE = "root-data-rule"
  const val ROOT_SETUP = "root-setup"
  const val ROOT_LOG = "root-log"
  const val ADB_WANTED = "adb-wanted"
  const val ADB_MODULE = "adb-module"
  const val NEIGHBOURS_LOOKED = "neighbours-looked"
  const val APP_LOCK = "app-lock"
  const val LOCK_ASKED = "lock-asked"
  const val LOCK_UNTOLD = "lock-untold"
  const val BUBBLES = "bubbles"
  const val BUBBLE_ANSWERS = "bubble-answers"
  const val SCREENSHOTS = "screenshots"
  const val SCREENSHOT_OBSTACLE = "screenshot-obstacle"
  const val MOCK_LOCATION = "mock-location"
  const val MOCK_TAKEN = "mock-location-taken"
  const val MOCK_UNTOLD = "mock-location-untold"
  const val MOCK_ASKED = "mock-location-asked"
  const val MOCK_BEGUN = "mock-location-begun"
  const val CAMERA = "camera"
  const val CAMERA_OBSTACLE = "camera-obstacle"
  const val CAMERA_SEEN = "camera-seen"
}

internal fun SQLiteDatabase.readSetting(name: String): String? =
  rawQuery("SELECT value FROM settings WHERE name = ?", arrayOf(name)).use { rows ->
    if (rows.moveToFirst()) rows.getString(0) else null
  }

internal fun SQLiteDatabase.saveSetting(name: String, value: String) {
  val row = ContentValues(2).apply {
    put("name", name)
    put("value", value)
  }
  insertWithOnConflict("settings", null, row, SQLiteDatabase.CONFLICT_REPLACE)
}

internal fun SQLiteDatabase.forgetSetting(name: String) {
  delete("settings", "name = ?", arrayOf(name))
}

internal fun ServiceDatabase.readSetting(name: String): String? = readableDatabase.readSetting(name)

internal fun ServiceDatabase.saveSetting(name: String, value: String?) =
  if (value == null) forgetSetting(name) else writableDatabase.saveSetting(name, value)

internal fun ServiceDatabase.forgetSetting(name: String) = writableDatabase.forgetSetting(name)
