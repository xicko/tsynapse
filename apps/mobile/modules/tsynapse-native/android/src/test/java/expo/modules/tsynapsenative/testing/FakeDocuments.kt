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

  @Volatile
  var isClosed = false

  fun store(name: String, content: ByteArray): Uri {
    val file = File.createTempFile("document", null).apply {
      deleteOnExit()
      writeBytes(content)
    }
    stored[name] = Stored(file, name)
    return Uri.parse("content://$DOCUMENTS/document/$name")
  }

  private val folders = mutableMapOf<String, MutableList<String>>()

  fun storeTree(paths: List<String>, content: ByteArray): Uri {
    val top = paths.first().substringBefore('/')
    paths.forEach { path ->
      store(path, content)
      stored[path] = Stored(stored.getValue(path).file, path.substringAfterLast('/'))
      val parts = path.split('/')
      parts.indices.drop(1).forEach { depth ->
        val children = folders.getOrPut(parts.take(depth).joinToString("/")) { mutableListOf() }
        parts.take(depth + 1).joinToString("/").let { if (it !in children) children += it }
      }
    }
    return DocumentsContract.buildTreeDocumentUri(DOCUMENTS, top)
  }

  private fun rowOf(id: String, columns: List<String>): Array<Any?> {
    val document = stored[id]
    return columns.map { column ->
      when (column) {
        DocumentsContract.Document.COLUMN_DOCUMENT_ID -> id

        DocumentsContract.Document.COLUMN_DISPLAY_NAME -> id.substringAfterLast('/')

        DocumentsContract.Document.COLUMN_MIME_TYPE ->
          if (id in folders) DocumentsContract.Document.MIME_TYPE_DIR else typeOf(id)

        DocumentsContract.Document.COLUMN_SIZE -> document?.size

        DocumentsContract.Document.COLUMN_LAST_MODIFIED -> document?.modifiedAt

        else -> 0
      }
    }.toTypedArray()
  }

  private fun typeOf(id: String) = if (id.endsWith(".png")) "image/png" else "video/mp4"

  private fun queryTree(uri: Uri, columns: List<String>): Cursor = MatrixCursor(columns.toTypedArray()).apply {
    val parts = uri.pathSegments
    val ids = if (parts.last() == "children") folders[parts[parts.lastIndex - 1]].orEmpty() else listOf(parts.last())
    ids.forEach { addRow(rowOf(it, columns)) }
  }

  override fun onCreate() = true

  override fun query(
    uri: Uri,
    projection: Array<out String>?,
    selection: String?,
    selectionArgs: Array<out String>?,
    sortOrder: String?,
  ): Cursor {
    if (isClosed) throw SecurityException("no access")
    if (DocumentsContract.isTreeUri(uri) && projection != null) return queryTree(uri, projection.toList())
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
