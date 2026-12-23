package expo.modules.tsynapsenative.testing

import android.content.ContentProvider
import android.content.ContentValues
import android.database.Cursor
import android.database.MatrixCursor
import android.net.Uri
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract
import android.provider.OpenableColumns
import org.robolectric.Robolectric
import java.io.File
import java.io.FileNotFoundException

internal const val DOCUMENTS = "documents.test"

internal class FakeDocuments : ContentProvider() {
  class Stored(val file: File, val name: String, var modifiedAt: Long? = 1_000, var size: Long? = file.length())

  val stored = mutableMapOf<String, Stored>()

  fun store(name: String, content: ByteArray): Uri {
    val file = File.createTempFile("document", null).apply { writeBytes(content) }
    stored[name] = Stored(file, name)
    return Uri.parse("content://$DOCUMENTS/document/$name")
  }

  override fun onCreate() = true

  override fun query(
    uri: Uri,
    projection: Array<out String>?,
    selection: String?,
    selectionArgs: Array<out String>?,
    sortOrder: String?,
  ): Cursor {
    val columns = arrayOf(
      OpenableColumns.DISPLAY_NAME,
      OpenableColumns.SIZE,
      DocumentsContract.Document.COLUMN_LAST_MODIFIED,
    )
    return MatrixCursor(columns).apply {
      stored[uri.lastPathSegment]?.let { addRow(arrayOf(it.name, it.size, it.modifiedAt)) }
    }
  }

  override fun getType(uri: Uri) = "video/mp4"

  override fun openFile(uri: Uri, mode: String): ParcelFileDescriptor {
    val document = stored[uri.lastPathSegment] ?: throw FileNotFoundException()
    return ParcelFileDescriptor.open(document.file, ParcelFileDescriptor.MODE_READ_ONLY)
  }

  override fun insert(uri: Uri, values: ContentValues?): Uri? = null

  override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?) = 0

  override fun update(uri: Uri, values: ContentValues?, selection: String?, selectionArgs: Array<out String>?) = 0

  companion object {
    fun install(): FakeDocuments = Robolectric.setupContentProvider(FakeDocuments::class.java, DOCUMENTS)
  }
}
