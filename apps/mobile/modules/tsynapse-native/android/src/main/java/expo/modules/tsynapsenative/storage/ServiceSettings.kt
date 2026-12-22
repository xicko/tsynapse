package expo.modules.tsynapsenative.storage

import android.content.ContentValues
import android.database.sqlite.SQLiteDatabase
import androidx.core.database.sqlite.transaction

internal enum class Connection(val value: String) {
  OK("ok"),
  LOST("lost"),
  REFUSED("refused"),
}

internal class ServiceSettings(private val database: ServiceDatabase) {
  val hubUrl: String?
    get() = database.readableDatabase.read(HUB_URL)

  val deviceId: String?
    get() = database.readableDatabase.read(DEVICE_ID)

  val hubIsOnTailnet: Boolean
    get() = isOn(ON_TAILNET, default = false)

  var connectionServiceEnabled: Boolean
    get() = isOn(CONNECTION_SERVICE, default = true)
    set(enabled) = write(CONNECTION_SERVICE, enabled.toString())

  var connectionNoticesEnabled: Boolean
    get() = isOn(CONNECTION_NOTICES, default = true)
    set(enabled) = write(CONNECTION_NOTICES, enabled.toString())

  var announcedConnection: Connection
    get() = database.readableDatabase.read(ANNOUNCED_CONNECTION).let { saved ->
      Connection.entries.find { it.value == saved } ?: Connection.OK
    }
    set(connection) = write(ANNOUNCED_CONNECTION, connection.value)

  var hasMagisk: Boolean
    get() = isOn(HAS_MAGISK, default = false)
    set(found) = write(HAS_MAGISK, found.toString())

  var otherModuleOpensPort: Boolean
    get() = isOn(OTHER_ADB_MODULE, default = false)
    set(found) = write(OTHER_ADB_MODULE, found.toString())

  var keptModule: String?
    get() = database.readableDatabase.read(KEPT_ADB_MODULE)
    set(sha256) = database.writableDatabase.run {
      if (sha256 == null) forget(KEPT_ADB_MODULE) else save(KEPT_ADB_MODULE, sha256)
    }

  val pushTokenIsOutdated: Boolean
    get() = isOn(PUSH_OUTDATED, default = false)

  fun useHub(hubUrl: String): Boolean = database.writableDatabase.transaction {
    val previous = read(HUB_URL)
    if (previous != hubUrl) {
      delete("waiting", null, null)
      perHub.forEach { forget(it) }
      save(HUB_URL, hubUrl)
      if (previous != null) save(PUSH_OUTDATED, true.toString())
    }
    previous != hubUrl
  }

  fun rememberDevice(hubUrl: String, deviceId: String, onTailnet: Boolean) =
    ifStillUsing(hubUrl) {
      save(DEVICE_ID, deviceId)
      if (onTailnet) save(ON_TAILNET, true.toString())
    }

  fun hasSentPushToken(hubUrl: String, deviceId: String, fingerprint: String): Boolean =
    database.readableDatabase.read(PUSH_SENT) == sentTo(hubUrl, deviceId, fingerprint)

  fun rememberPushToken(hubUrl: String, deviceId: String, fingerprint: String) =
    ifStillUsing(hubUrl) { save(PUSH_SENT, sentTo(hubUrl, deviceId, fingerprint)) }

  fun forgetSentPushToken() {
    database.writableDatabase.forget(PUSH_SENT)
  }

  fun pushTokenWasRenewed() {
    database.writableDatabase.forget(PUSH_OUTDATED)
  }

  fun rememberOpenedMessage(messageId: String): Boolean = database.writableDatabase.transaction {
    val opened = read(OPENED_MESSAGES)?.lines().orEmpty()
    val isNew = messageId !in opened
    if (isNew) save(OPENED_MESSAGES, (opened + messageId).takeLast(MOST_OPENED_MESSAGES).joinToString("\n"))
    isNew
  }

  private fun sentTo(hubUrl: String, deviceId: String, fingerprint: String) = "$hubUrl $deviceId $fingerprint"

  private fun isOn(name: String, default: Boolean): Boolean =
    database.readableDatabase.read(name)?.toBooleanStrictOrNull() ?: default

  private fun write(name: String, value: String) = database.writableDatabase.save(name, value)

  private fun ifStillUsing(hubUrl: String, change: SQLiteDatabase.() -> Unit) =
    database.writableDatabase.transaction {
      if (read(HUB_URL) == hubUrl) change()
    }

  private fun SQLiteDatabase.read(name: String): String? =
    rawQuery("SELECT value FROM settings WHERE name = ?", arrayOf(name)).use { rows ->
      if (rows.moveToFirst()) rows.getString(0) else null
    }

  private fun SQLiteDatabase.save(name: String, value: String) {
    val row = ContentValues(2).apply {
      put("name", name)
      put("value", value)
    }
    insertWithOnConflict("settings", null, row, SQLiteDatabase.CONFLICT_REPLACE)
  }

  private fun SQLiteDatabase.forget(name: String) {
    delete("settings", "name = ?", arrayOf(name))
  }

  private companion object {
    const val HUB_URL = "hub-url"
    const val DEVICE_ID = "device-id"
    const val ON_TAILNET = "hub-on-tailnet"
    const val ANNOUNCED_CONNECTION = "announced-connection"
    const val CONNECTION_SERVICE = "connection-service"
    const val CONNECTION_NOTICES = "connection-notices"
    const val PUSH_SENT = "push-token-sent"
    const val PUSH_OUTDATED = "push-token-outdated"
    const val OPENED_MESSAGES = "opened-messages"
    const val HAS_MAGISK = "has-magisk"
    const val OTHER_ADB_MODULE = "other-adb-module"
    const val KEPT_ADB_MODULE = "kept-adb-module"
    const val MOST_OPENED_MESSAGES = 100
    val perHub = listOf(DEVICE_ID, ON_TAILNET, ANNOUNCED_CONNECTION, PUSH_SENT)
  }
}
