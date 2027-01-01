package expo.modules.tsynapsenative.storage

import android.database.sqlite.SQLiteDatabase
import android.util.Base64
import androidx.core.database.sqlite.transaction
import expo.modules.tsynapsenative.connection.RescueRecord
import expo.modules.tsynapsenative.storage.SettingName.ADB_PORT
import expo.modules.tsynapsenative.storage.SettingName.ANNOUNCED_CONNECTION
import expo.modules.tsynapsenative.storage.SettingName.ANSWERS_FROM_ELSEWHERE
import expo.modules.tsynapsenative.storage.SettingName.APP_LOCK
import expo.modules.tsynapsenative.storage.SettingName.BUBBLES
import expo.modules.tsynapsenative.storage.SettingName.BUBBLE_ANSWERS
import expo.modules.tsynapsenative.storage.SettingName.CAMERA
import expo.modules.tsynapsenative.storage.SettingName.CAMERA_OBSTACLE
import expo.modules.tsynapsenative.storage.SettingName.CAMERA_SEEN
import expo.modules.tsynapsenative.storage.SettingName.COMMAND_TILE
import expo.modules.tsynapsenative.storage.SettingName.CONNECTION_NOTICES
import expo.modules.tsynapsenative.storage.SettingName.CONNECTION_SERVICE
import expo.modules.tsynapsenative.storage.SettingName.DECLINED_FILES
import expo.modules.tsynapsenative.storage.SettingName.DEVICE_ID
import expo.modules.tsynapsenative.storage.SettingName.FACTS_SENT
import expo.modules.tsynapsenative.storage.SettingName.FETCHES_FILES
import expo.modules.tsynapsenative.storage.SettingName.HUB_URL
import expo.modules.tsynapsenative.storage.SettingName.LARGE_FILES_OVER_MOBILE_DATA
import expo.modules.tsynapsenative.storage.SettingName.LAST_ARRIVAL
import expo.modules.tsynapsenative.storage.SettingName.LAST_MESSAGE
import expo.modules.tsynapsenative.storage.SettingName.LAST_STOP
import expo.modules.tsynapsenative.storage.SettingName.LOCK_ASKED
import expo.modules.tsynapsenative.storage.SettingName.LOCK_UNTOLD
import expo.modules.tsynapsenative.storage.SettingName.MESSAGES_LOST
import expo.modules.tsynapsenative.storage.SettingName.MOCK_ASKED
import expo.modules.tsynapsenative.storage.SettingName.MOCK_BEGUN
import expo.modules.tsynapsenative.storage.SettingName.MOCK_LOCATION
import expo.modules.tsynapsenative.storage.SettingName.MOCK_UNTOLD
import expo.modules.tsynapsenative.storage.SettingName.NEIGHBOURS_LOOKED
import expo.modules.tsynapsenative.storage.SettingName.ON_TAILNET
import expo.modules.tsynapsenative.storage.SettingName.OPENED_MESSAGES
import expo.modules.tsynapsenative.storage.SettingName.OPENED_SHARE
import expo.modules.tsynapsenative.storage.SettingName.PUSH_OUTDATED
import expo.modules.tsynapsenative.storage.SettingName.PUSH_SEAL
import expo.modules.tsynapsenative.storage.SettingName.PUSH_SENT
import expo.modules.tsynapsenative.storage.SettingName.REPORT_SENT
import expo.modules.tsynapsenative.storage.SettingName.RESCUE
import expo.modules.tsynapsenative.storage.SettingName.SCREENSHOTS
import expo.modules.tsynapsenative.storage.SettingName.SCREENSHOT_OBSTACLE
import expo.modules.tsynapsenative.storage.SettingName.SENDS_COPIES
import expo.modules.tsynapsenative.storage.SettingName.SEND_TILE
import expo.modules.tsynapsenative.storage.SettingName.SHARE_TARGETS
import expo.modules.tsynapsenative.storage.SettingName.TAILNET_LEFT_OFF
import expo.modules.tsynapsenative.storage.SettingName.TAKEN_FILES
import expo.modules.tsynapsenative.storage.SettingName.TAKES_COPIES
import expo.modules.tsynapsenative.storage.SettingName.TELLS_USE
import expo.modules.tsynapsenative.storage.SettingName.TOLD_ARRIVALS
import expo.modules.tsynapsenative.storage.SettingName.TOLD_GROUPS
import expo.modules.tsynapsenative.storage.SettingName.TOLD_WAITING
import expo.modules.tsynapsenative.storage.SettingName.TOOK_BACK
import expo.modules.tsynapsenative.storage.SettingName.TRUSTED_APPS
import expo.modules.tsynapsenative.storage.SettingName.WAKE_TILE
import expo.modules.tsynapsenative.storage.SettingName.WIDGET_AGENTS
import expo.modules.tsynapsenative.storage.SettingName.WIDGET_CHOICES
import expo.modules.tsynapsenative.storage.SettingName.WIDGET_COMMANDS
import expo.modules.tsynapsenative.storage.SettingName.WIDGET_DEVICES
import expo.modules.tsynapsenative.storage.SettingName.WIDGET_REQUESTS
import expo.modules.tsynapsenative.storage.SettingName.WORK_PUT_AWAY

internal enum class Connection(val value: String) {
  OK("ok"),
  LOST("lost"),
  AWAY("away"),
  REFUSED("refused"),
}

private const val MOST_REMEMBERED = 100
private const val MOST_FILES_REMEMBERED = 1_000

private val perHub = listOf(
  DEVICE_ID,
  ON_TAILNET,
  ANNOUNCED_CONNECTION,
  PUSH_SENT,
  PUSH_SEAL,
  LAST_MESSAGE,
  MESSAGES_LOST,
  TOOK_BACK,
  REPORT_SENT,
  FACTS_SENT,
  NEIGHBOURS_LOOKED,
  WAKE_TILE,
  COMMAND_TILE,
  LAST_ARRIVAL,
  TOLD_ARRIVALS,
  SENDS_COPIES,
  ANSWERS_FROM_ELSEWHERE,
  TELLS_USE,
  WIDGET_DEVICES,
  WIDGET_AGENTS,
  WIDGET_REQUESTS,
  WIDGET_COMMANDS,
  WIDGET_CHOICES,
  SHARE_TARGETS,
  TRUSTED_APPS,
  BUBBLES,
  BUBBLE_ANSWERS,
  SCREENSHOTS,
  SCREENSHOT_OBSTACLE,
  CAMERA,
  CAMERA_OBSTACLE,
  CAMERA_SEEN,
  WORK_PUT_AWAY,
  RESCUE,
  MOCK_LOCATION,
  MOCK_UNTOLD,
  MOCK_ASKED,
  MOCK_BEGUN,
)

private val goesAlong = setOf(
  BUBBLE_ANSWERS,
  WAKE_TILE,
  COMMAND_TILE,
  TRUSTED_APPS,
  SCREENSHOTS,
  SENDS_COPIES,
  CAMERA,
  ANSWERS_FROM_ELSEWHERE,
  TELLS_USE,
  WIDGET_CHOICES,
)

internal class ServiceSettings(
  private val database: ServiceDatabase,
  private val now: () -> Long = System::currentTimeMillis,
) {
  val hubUrl: String?
    get() = database.readSetting(HUB_URL)

  val deviceId: String?
    get() = database.readSetting(DEVICE_ID)

  val hubIsOnTailnet: Boolean
    get() = isOn(ON_TAILNET, default = false)

  var connectionServiceEnabled: Boolean
    get() = isOn(CONNECTION_SERVICE, default = true)
    set(enabled) = database.saveSetting(CONNECTION_SERVICE, enabled.toString())

  var connectionNoticesEnabled: Boolean
    get() = isOn(CONNECTION_NOTICES, default = true)
    set(enabled) = database.saveSetting(CONNECTION_NOTICES, enabled.toString())

  var tailnetLeftOff: Boolean
    get() = isOn(TAILNET_LEFT_OFF, default = false)
    set(leftOff) = database.saveSetting(TAILNET_LEFT_OFF, leftOff.toString())

  var rescue: RescueRecord
    get() = RescueRecord.read(database.readSetting(RESCUE))
    set(record) = database.saveSetting(RESCUE, record.write())

  var largeFilesOverMobileData: Boolean
    get() = isOn(LARGE_FILES_OVER_MOBILE_DATA, default = false)
    set(enabled) = database.saveSetting(LARGE_FILES_OVER_MOBILE_DATA, enabled.toString())

  var fetchesFiles: Boolean
    get() = isOn(FETCHES_FILES, default = true)
    set(enabled) = database.saveSetting(FETCHES_FILES, enabled.toString())

  val takenFiles: List<String>
    get() = database.readableDatabase.readList(TAKEN_FILES)

  val declinedFiles: List<String>
    get() = database.readableDatabase.readList(DECLINED_FILES)

  var lastStop: Long?
    get() = database.readSetting(LAST_STOP)?.toLongOrNull()
    set(stoppedAt) = database.saveSetting(LAST_STOP, stoppedAt.toString())

  var lastMessageAt: Long?
    get() = database.readSetting(LAST_MESSAGE)?.toLongOrNull()
    set(receivedAt) = database.saveSetting(LAST_MESSAGE, receivedAt.toString())

  var messagesLostSince: Long?
    get() = database.readSetting(MESSAGES_LOST)?.toLongOrNull()
    set(moment) {
      database.saveSetting(MESSAGES_LOST, moment?.toString())
    }

  var tookBackAt: Long
    get() = database.readSetting(TOOK_BACK)?.toLongOrNull() ?: 0
    set(moment) = database.saveSetting(TOOK_BACK, moment.toString())

  var workPutAway: Long?
    get() = database.readSetting(WORK_PUT_AWAY)?.toLongOrNull()
    set(begun) {
      database.saveSetting(WORK_PUT_AWAY, begun?.toString())
    }

  var toldWaiting: String
    get() = database.readSetting(TOLD_WAITING).orEmpty()
    set(waiting) = database.saveSetting(TOLD_WAITING, waiting)

  var announcedConnection: Connection
    get() = database.readSetting(ANNOUNCED_CONNECTION).let { saved ->
      Connection.entries.find { it.value == saved } ?: Connection.OK
    }
    set(connection) = database.saveSetting(ANNOUNCED_CONNECTION, connection.value)

  var shareTargets: String?
    get() = database.readSetting(SHARE_TARGETS)
    set(targets) {
      database.saveSetting(SHARE_TARGETS, targets)
    }

  var appLock: String?
    get() = database.readSetting(APP_LOCK)
    set(lock) = database.saveSetting(APP_LOCK, lock.orEmpty())

  var lockWasAsked: Boolean
    get() = isOn(LOCK_ASKED, default = false)
    set(asked) = database.saveSetting(LOCK_ASKED, asked.toString())

  var untoldLock: Boolean?
    get() = database.readSetting(LOCK_UNTOLD)?.toBooleanStrictOrNull()
    set(locked) = database.saveSetting(LOCK_UNTOLD, locked?.toString().orEmpty())

  var neighboursLookedAt: Long?
    get() = database.readSetting(NEIGHBOURS_LOOKED)?.toLongOrNull()
    set(lookedAt) = database.saveSetting(NEIGHBOURS_LOOKED, lookedAt.toString())

  var takesCopies: Boolean
    get() = isOn(TAKES_COPIES, default = true)
    set(enabled) = database.saveSetting(TAKES_COPIES, enabled.toString())

  var sendsCopies: Boolean
    get() = isOn(SENDS_COPIES, default = false)
    set(enabled) = database.saveSetting(SENDS_COPIES, enabled.toString())

  var takesAnswersFromElsewhere: Boolean
    get() = isOn(ANSWERS_FROM_ELSEWHERE, default = false)
    set(enabled) = database.saveSetting(ANSWERS_FROM_ELSEWHERE, enabled.toString())

  var tellsUse: Boolean
    get() = isOn(TELLS_USE, default = false)
    set(enabled) = database.saveSetting(TELLS_USE, enabled.toString())

  var lastArrival: String?
    get() = database.readSetting(LAST_ARRIVAL)
    set(clipId) = database.saveSetting(LAST_ARRIVAL, clipId.orEmpty())

  var hasToldAboutArrivals: Boolean
    get() = isOn(TOLD_ARRIVALS, default = false)
    set(told) = database.saveSetting(TOLD_ARRIVALS, told.toString())

  var hasSendTile: Boolean
    get() = isOn(SEND_TILE, default = false)
    set(isThere) = database.saveSetting(SEND_TILE, isThere.toString())

  var trustedApps: String?
    get() = database.readSetting(TRUSTED_APPS)
    set(apps) = database.saveSetting(TRUSTED_APPS, apps.orEmpty())

  val adbPort: Int?
    get() = database.readSetting(ADB_PORT)?.toIntOrNull()

  val pushTokenIsOutdated: Boolean
    get() = isOn(PUSH_OUTDATED, default = false)

  fun useHub(hubUrl: String, before: String? = null): Boolean = database.writableDatabase.transaction {
    val previous = readSetting(HUB_URL)
    if (previous != hubUrl) {
      val isTheSame = before != null && previous == before
      if (!isTheSame) emptyQueue(now())
      perHub.filterNot { isTheSame && it in goesAlong }.forEach { forgetSetting(it) }
      before?.let { moveTransfers(it, hubUrl) }
      forgetKeptMessages()
      saveSetting(HUB_URL, hubUrl)
      if (previous != null) saveSetting(PUSH_OUTDATED, true.toString())
    }
    previous != hubUrl
  }

  fun rememberDevice(hubUrl: String, deviceId: String, onTailnet: Boolean) =
    ifStillUsing(hubUrl) {
      saveSetting(DEVICE_ID, deviceId)
      if (onTailnet) saveSetting(ON_TAILNET, true.toString())
    }

  fun hasSentPushToken(hubUrl: String, deviceId: String, fingerprint: String, during: LongRange): Boolean =
    wasSent(PUSH_SENT, sentTo(hubUrl, deviceId, fingerprint), during)

  fun rememberPushToken(hubUrl: String, deviceId: String, fingerprint: String, sentAt: Long) =
    ifStillUsing(hubUrl) { saveSetting(PUSH_SENT, "$sentAt ${sentTo(hubUrl, deviceId, fingerprint)}") }

  fun hasSentFacts(facts: String, during: LongRange): Boolean = wasSent(FACTS_SENT, facts, during)

  fun rememberFacts(hubUrl: String, facts: String, sentAt: Long) =
    ifStillUsing(hubUrl) { saveSetting(FACTS_SENT, "$sentAt $facts") }

  var widgetChoices: String?
    get() = database.readSetting(WIDGET_CHOICES)
    set(value) = database.saveSetting(WIDGET_CHOICES, value)

  fun listing(name: String): String? = database.readSetting(name)

  fun rememberListing(hubUrl: String, name: String, listing: String) = ifStillUsing(hubUrl) { saveSetting(name, listing) }

  val pushSealKey: ByteArray?
    get() = database.readSetting(PUSH_SEAL)?.let { Base64.decode(it, Base64.NO_WRAP) }

  fun agreeOnPushSeal(hubUrl: String, key: ByteArray) =
    ifStillUsing(hubUrl) { saveSetting(PUSH_SEAL, Base64.encodeToString(key, Base64.NO_WRAP)) }

  fun forgetPushSeal(hubUrl: String) = ifStillUsing(hubUrl) { forgetSetting(PUSH_SEAL) }

  val hasSentAPushToken: Boolean
    get() = database.readSetting(PUSH_SENT) != null

  fun forgetSentPushToken() {
    database.forgetSetting(PUSH_SENT)
  }

  fun pushTokenWasRenewed() {
    database.forgetSetting(PUSH_OUTDATED)
  }

  fun rememberAdbPort(port: Int) = database.saveSetting(ADB_PORT, port.toString())

  fun rememberOpenedMessage(messageId: String): Boolean = addToList(OPENED_MESSAGES, messageId)

  fun rememberTakenFile(fileId: String): Boolean = addToList(TAKEN_FILES, fileId, MOST_FILES_REMEMBERED)

  fun rememberDeclinedFile(fileId: String): Boolean = addToList(DECLINED_FILES, fileId, MOST_FILES_REMEMBERED)

  fun rememberToldGroup(news: String): Boolean = addToList(TOLD_GROUPS, news)

  fun rememberShare(share: String): Boolean = database.writableDatabase.transaction {
    val isNew = readSetting(OPENED_SHARE) != share
    if (isNew) saveSetting(OPENED_SHARE, share)
    isNew
  }

  private fun addToList(name: String, item: String, most: Int = MOST_REMEMBERED): Boolean =
    database.writableDatabase.transaction {
      val known = readList(name)
      val isNew = item !in known
      if (isNew) saveSetting(name, (known + item).takeLast(most).joinToString("\n"))
      isNew
    }

  private fun SQLiteDatabase.readList(name: String): List<String> = readSetting(name)?.lines().orEmpty()

  private fun wasSent(name: String, what: String, during: LongRange): Boolean {
    val sent = database.readSetting(name) ?: return false
    return sent.substringAfter(' ') == what && (sent.substringBefore(' ').toLongOrNull() ?: 0) in during
  }

  private fun sentTo(hubUrl: String, deviceId: String, fingerprint: String) = "$hubUrl $deviceId $fingerprint"

  private fun isOn(name: String, default: Boolean): Boolean =
    database.readSetting(name)?.toBooleanStrictOrNull() ?: default

  private fun <T> ifStillUsing(hubUrl: String, change: SQLiteDatabase.() -> T): T? =
    database.writableDatabase.transaction {
      if (readSetting(HUB_URL) == hubUrl) change() else null
    }
}
