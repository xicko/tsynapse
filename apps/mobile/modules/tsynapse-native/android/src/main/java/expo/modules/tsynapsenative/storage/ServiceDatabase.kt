package expo.modules.tsynapsenative.storage

import android.content.Context
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteOpenHelper
import androidx.core.database.sqlite.transaction
import org.json.JSONException
import org.json.JSONObject
import java.io.File

private const val FILE_NAME = "tsynapse-services.db"
private const val VERSION = 12

private const val TRANSFERS = """
  CREATE TABLE transfers (
    id TEXT PRIMARY KEY,
    direction TEXT NOT NULL,
    hub_url TEXT NOT NULL,
    name TEXT NOT NULL,
    size INTEGER NOT NULL,
    started_at INTEGER NOT NULL,
    media_type TEXT,
    sha256 TEXT,
    done INTEGER NOT NULL,
    state TEXT NOT NULL,
    problem TEXT,
    detail TEXT,
    changed_at INTEGER NOT NULL,
    source_uri TEXT,
    source_size INTEGER,
    source_modified_at INTEGER,
    recipient_id TEXT,
    recipient_name TEXT,
    keep_seconds INTEGER,
    upload_id TEXT,
    idempotency_key TEXT,
    direct_key TEXT,
    way TEXT,
    discarded_at TEXT,
    is_unchecked INTEGER NOT NULL,
    uses_mobile_data INTEGER NOT NULL DEFAULT 0,
    file_id TEXT,
    file_name TEXT,
    saved_uri TEXT,
    saved_in TEXT,
    group_key TEXT,
    group_name TEXT,
    group_count INTEGER,
    group_size INTEGER,
    group_is_folder INTEGER,
    folder TEXT,
    recipient_is_phone INTEGER NOT NULL DEFAULT 0,
    offer_id TEXT
  )
"""

private const val MOBILE_DATA_SINCE_VERSION_FOUR =
  "ALTER TABLE transfers ADD COLUMN uses_mobile_data INTEGER NOT NULL DEFAULT 0"

private val sinceVersionFive = listOf(
  "ALTER TABLE waiting ADD COLUMN is_silent INTEGER NOT NULL DEFAULT 0",
  "ALTER TABLE waiting ADD COLUMN is_update INTEGER NOT NULL DEFAULT 0",
)

private val sinceVersionSix = listOf(
  "saved_uri TEXT",
  "saved_in TEXT",
  "group_key TEXT",
  "group_name TEXT",
  "group_count INTEGER",
  "group_size INTEGER",
  "group_is_folder INTEGER",
  "folder TEXT",
).map { "ALTER TABLE transfers ADD COLUMN $it" }

private val sinceVersionNine = listOf(
  "ALTER TABLE transfers ADD COLUMN recipient_is_phone INTEGER NOT NULL DEFAULT 0",
  "ALTER TABLE transfers ADD COLUMN offer_id TEXT",
)

private const val REMOVALS = """
  CREATE TABLE removals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kind TEXT NOT NULL,
    item_key TEXT NOT NULL,
    message_id TEXT NOT NULL,
    removed_at INTEGER NOT NULL,
    ending TEXT NOT NULL DEFAULT '',
    UNIQUE (kind, item_key)
  )
"""

private const val ENDING_SINCE_VERSION_ELEVEN = "ALTER TABLE removals ADD COLUMN ending TEXT NOT NULL DEFAULT ''"

private const val SENT_SCREENSHOTS = """
  CREATE TABLE IF NOT EXISTS sent_screenshots (
    document_id TEXT NOT NULL,
    taken_at INTEGER NOT NULL,
    size INTEGER NOT NULL,
    sent_at INTEGER NOT NULL,
    PRIMARY KEY (document_id, taken_at, size)
  )
"""

private val sentPhotos = listOf(
  """
  CREATE TABLE IF NOT EXISTS sent_photos (
    computer_id TEXT NOT NULL,
    media_id TEXT NOT NULL,
    taken_at INTEGER NOT NULL,
    size INTEGER NOT NULL,
    sha256 TEXT NOT NULL,
    sent_at INTEGER NOT NULL,
    PRIMARY KEY (computer_id, media_id, taken_at, size)
  )
  """,
  "CREATE INDEX IF NOT EXISTS sent_photos_content ON sent_photos (computer_id, sha256)",
)

private const val KEPT_MESSAGES = """
  CREATE TABLE kept_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    item_key TEXT NOT NULL UNIQUE,
    message_id TEXT NOT NULL,
    sent_at INTEGER NOT NULL,
    shown_at INTEGER NOT NULL,
    ends_at INTEGER,
    session_id TEXT,
    content TEXT NOT NULL
  )
"""

internal class ServiceDatabase(private val context: Context) :
  SQLiteOpenHelper(context, File(context.noBackupFilesDir, FILE_NAME).path, null, VERSION) {

  init {
    setWriteAheadLoggingEnabled(true)
  }

  val freeSpace: Long
    get() = context.noBackupFilesDir.usableSpace

  fun emptyLog() {
    writableDatabase.rawQuery("PRAGMA wal_checkpoint(TRUNCATE)", null).use { it.moveToFirst() }
  }

  override fun onCreate(database: SQLiteDatabase) {
    database.execSQL("CREATE TABLE settings (name TEXT PRIMARY KEY, value TEXT NOT NULL)")
    createQueue(database)
    createTransfers(database)
    database.execSQL(SENT_SCREENSHOTS.trimIndent())
    createSentPhotos(database)
    createKeptMessages(database)
  }

  override fun onOpen(database: SQLiteDatabase) {
    if (database.isReadOnly) return
    database.transaction { rawQuery("PRAGMA secure_delete = ON", null).use { it.moveToFirst() } }
  }

  override fun onUpgrade(database: SQLiteDatabase, oldVersion: Int, newVersion: Int) {
    if (oldVersion < 2) keepQueueOfVersionOne(database)
    if (oldVersion < 3) createTransfers(database)
    if (oldVersion == 3) database.execSQL(MOBILE_DATA_SINCE_VERSION_FOUR)
    if (oldVersion in 2..4) {
      sinceVersionFive.forEach(database::execSQL)
      database.execSQL(REMOVALS.trimIndent())
    }
    if (oldVersion in 3..5) sinceVersionSix.forEach(database::execSQL)
    if (oldVersion < 7) database.execSQL(SENT_SCREENSHOTS.trimIndent())
    if (oldVersion < 8) createKeptMessages(database)
    if (oldVersion in 3..8) sinceVersionNine.forEach(database::execSQL)
    if (oldVersion < 10) database.emptyQueueThatWaitedForTheHub(System.currentTimeMillis())
    if (oldVersion in 5..10) database.execSQL(ENDING_SINCE_VERSION_ELEVEN)
    if (oldVersion < 12) createSentPhotos(database)
  }

  override fun onDowngrade(database: SQLiteDatabase, oldVersion: Int, newVersion: Int) {
    for (table in listOf("waiting", "dropped", "shown", "seen_messages", "removals")) database.execSQL("DROP TABLE IF EXISTS $table")
    createQueue(database)
    createTransfers(database)
    createKeptMessages(database)
  }

  private fun keepQueueOfVersionOne(database: SQLiteDatabase) {
    database.execSQL("ALTER TABLE waiting RENAME TO waiting_before")
    createQueue(database)
    copyQueueOfVersionOne(database)
    database.execSQL("DROP TABLE waiting_before")
  }

  private fun createQueue(database: SQLiteDatabase) = listOf(
    """
    CREATE TABLE waiting (
      id INTEGER PRIMARY KEY AUTOINCREMENT,
      app_id TEXT NOT NULL,
      size INTEGER NOT NULL,
      stored_at INTEGER NOT NULL,
      shown_key TEXT NOT NULL,
      is_message INTEGER NOT NULL,
      is_dismissed INTEGER NOT NULL DEFAULT 0,
      is_silent INTEGER NOT NULL DEFAULT 0,
      is_update INTEGER NOT NULL DEFAULT 0,
      body TEXT NOT NULL
    )
    """,
    "CREATE INDEX waiting_app ON waiting (app_id, id, size)",
    "CREATE INDEX waiting_age ON waiting (stored_at)",
    "CREATE INDEX waiting_key ON waiting (shown_key)",
    """
    CREATE TABLE dropped (
      app_id TEXT PRIMARY KEY,
      count INTEGER NOT NULL,
      first_at INTEGER NOT NULL,
      last_at INTEGER NOT NULL
    )
    """,
    "CREATE TABLE shown (id INTEGER PRIMARY KEY AUTOINCREMENT, shown_key TEXT NOT NULL UNIQUE, content TEXT NOT NULL)",
    "CREATE TABLE seen_messages (id INTEGER PRIMARY KEY AUTOINCREMENT, fingerprint TEXT NOT NULL UNIQUE)",
    REMOVALS,
  ).forEach { database.execSQL(it.trimIndent()) }

  private fun createTransfers(database: SQLiteDatabase) {
    database.execSQL("DROP TABLE IF EXISTS transfers")
    database.execSQL(TRANSFERS.trimIndent())
  }

  private fun createSentPhotos(database: SQLiteDatabase) = sentPhotos.forEach { database.execSQL(it.trimIndent()) }

  private fun createKeptMessages(database: SQLiteDatabase) {
    database.execSQL("DROP TABLE IF EXISTS kept_messages")
    database.execSQL(KEPT_MESSAGES.trimIndent())
  }

  private fun copyQueueOfVersionOne(database: SQLiteDatabase) {
    database.rawQuery("SELECT body, stored_at FROM waiting_before ORDER BY failures, id", null).use { rows ->
      while (rows.moveToNext()) {
        val body = rows.getString(0)
        database.insertWaiting(NewNotification(appId = appIdIn(body), body = body), storedAt = rows.getLong(1))
      }
    }
  }

  private fun appIdIn(body: String): String = try {
    JSONObject(body).optString("appId")
  } catch (_: JSONException) {
    ""
  }
}
