package expo.modules.tsynapsenative.testing

import android.database.sqlite.SQLiteDatabase
import expo.modules.tsynapsenative.storage.ServiceDatabase
import java.io.File

internal fun ServiceDatabase.goBackTo(version: Int, change: (SQLiteDatabase) -> Unit = {}) {
  close()
  val file = File(context.noBackupFilesDir, "tsynapse-services.db")
  SQLiteDatabase.openDatabase(file.path, null, 0).use { old ->
    old.execSQL("ALTER TABLE transfers DROP COLUMN saved_uri")
    if (version < 5) {
      old.execSQL("DROP TABLE removals")
      old.execSQL("ALTER TABLE waiting DROP COLUMN is_silent")
      old.execSQL("ALTER TABLE waiting DROP COLUMN is_update")
    }
    change(old)
    old.version = version
  }
}
