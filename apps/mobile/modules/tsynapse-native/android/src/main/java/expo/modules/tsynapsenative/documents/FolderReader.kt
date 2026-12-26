package expo.modules.tsynapsenative.documents

import android.content.ContentResolver
import android.database.Cursor
import android.net.Uri
import android.provider.DocumentsContract
import java.io.FileNotFoundException
import java.io.IOException
import android.provider.DocumentsContract.Document as Columns

private val madeBySystem = setOf(".nomedia", ".thumbnails", ".DS_Store", "Thumbs.db", "desktop.ini")
private val columns = arrayOf(
  Columns.COLUMN_DOCUMENT_ID,
  Columns.COLUMN_DISPLAY_NAME,
  Columns.COLUMN_MIME_TYPE,
  Columns.COLUMN_SIZE,
  Columns.COLUMN_LAST_MODIFIED,
  Columns.COLUMN_FLAGS,
)

internal class FileInFolder(val document: Document, val folder: String)

internal class TooManyFilesException(val count: Int) : IOException("the folder has too many files")

internal class FolderReader(private val resolver: ContentResolver, private val documents: Documents) {
  private class Folder(val id: String, val path: String)

  fun read(tree: Uri, most: Int, mostCounted: Int): List<FileInFolder> {
    val top = DocumentsContract.getTreeDocumentId(tree)
    val waiting = ArrayDeque(listOf(Folder(top, nameOf(tree, top))))
    val seen = mutableSetOf(top)
    val found = mutableListOf<FileInFolder>()
    var beyond = 0
    while (waiting.isNotEmpty()) {
      val folder = waiting.removeFirst()
      forEachIn(tree, folder) { row ->
        val id = row.getString(0)
        when {
          row.getString(1) in madeBySystem || row.isVirtual -> Unit

          row.getString(2) != Columns.MIME_TYPE_DIR && found.size == most -> {
            beyond += 1
            if (most + beyond > mostCounted) throw TooManyFilesException(most + beyond)
          }

          row.getString(2) != Columns.MIME_TYPE_DIR -> {
            val uri = DocumentsContract.buildDocumentUriUsingTree(tree, id)
            documents.describe(uri, row)?.let { found += FileInFolder(it, folder.path) }
          }

          seen.add(id) -> waiting += Folder(id, "${folder.path}/${partOf(row.getString(1))}")
        }
      }
    }
    if (beyond > 0) throw TooManyFilesException(most + beyond)
    return found
  }

  private fun forEachIn(tree: Uri, folder: Folder, act: (Cursor) -> Unit) = asking {
    val children = DocumentsContract.buildChildDocumentsUriUsingTree(tree, folder.id)
    resolver.query(children, columns, null, null, null)?.use { rows -> while (rows.moveToNext()) act(rows) }
      ?: throw FileNotFoundException("the folder is gone")
  }

  private fun nameOf(tree: Uri, id: String): String = asking {
    val uri = DocumentsContract.buildDocumentUriUsingTree(tree, id)
    val name = resolver.query(uri, arrayOf(Columns.COLUMN_DISPLAY_NAME), null, null, null)
      ?.use { row -> if (row.moveToFirst()) row.getString(0) else null }
    partOf(name)
  }

  private fun <T> asking(ask: () -> T): T = try {
    ask()
  } catch (failure: RuntimeException) {
    throw IOException("the folder cannot be read", failure)
  }

  private fun partOf(name: String?): String {
    val part = name.orEmpty().replace('/', '_').trim()
    return if (part.isEmpty() || part.all { it == '.' }) "Folder" else part
  }

  private val Cursor.isVirtual: Boolean
    get() = getInt(columns.lastIndex) and Columns.FLAG_VIRTUAL_DOCUMENT != 0
}
