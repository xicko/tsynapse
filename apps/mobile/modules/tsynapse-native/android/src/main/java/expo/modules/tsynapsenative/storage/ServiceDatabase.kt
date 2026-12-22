package expo.modules.tsynapsenative.storage

import android.content.Context
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteOpenHelper
import java.io.File

private const val FILE_NAME = "tsynapse-services.db"
private const val VERSION = 1

internal class ServiceDatabase(context: Context) :
  SQLiteOpenHelper(context, File(context.noBackupFilesDir, FILE_NAME).path, null, VERSION) {

  init {
    setWriteAheadLoggingEnabled(true)
  }

  override fun onCreate(database: SQLiteDatabase) {
    database.execSQL("CREATE TABLE settings (name TEXT PRIMARY KEY, value TEXT NOT NULL)")
    database.execSQL(
      """
      CREATE TABLE waiting (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        body TEXT NOT NULL,
        stored_at INTEGER NOT NULL,
        failures INTEGER NOT NULL DEFAULT 0
      )
      """.trimIndent()
    )
  }

  override fun onUpgrade(database: SQLiteDatabase, oldVersion: Int, newVersion: Int) = recreate(database)

  override fun onDowngrade(database: SQLiteDatabase, oldVersion: Int, newVersion: Int) = recreate(database)

  private fun recreate(database: SQLiteDatabase) {
    database.execSQL("DROP TABLE IF EXISTS settings")
    database.execSQL("DROP TABLE IF EXISTS waiting")
    onCreate(database)
  }
}
