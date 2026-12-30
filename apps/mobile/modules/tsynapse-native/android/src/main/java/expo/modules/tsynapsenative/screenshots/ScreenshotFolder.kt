package expo.modules.tsynapsenative.screenshots

import android.content.ContentResolver
import android.database.Cursor
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.DocumentsContract
import expo.modules.tsynapsenative.shelves.Picture
import java.io.File
import android.provider.DocumentsContract.Document as Columns

private const val STORAGE = "com.android.externalstorage.documents"
private const val MAIN_STORAGE = "primary"
private const val NAME = "Screenshots"

private val columns = arrayOf(
  Columns.COLUMN_DOCUMENT_ID,
  Columns.COLUMN_DISPLAY_NAME,
  Columns.COLUMN_MIME_TYPE,
  Columns.COLUMN_SIZE,
  Columns.COLUMN_LAST_MODIFIED,
)

internal class ScreenshotFolder(private val resolver: ContentResolver, private val storage: String = STORAGE) {
  fun usualPlace(
    maker: String = Build.MANUFACTURER,
    isThere: (String) -> Boolean = { File(Environment.getExternalStorageDirectory(), it).isDirectory },
  ): Uri {
    val inPictures = "${Environment.DIRECTORY_PICTURES}/$NAME"
    val inCamera = "${Environment.DIRECTORY_DCIM}/$NAME"
    val likely = if (maker.equals("samsung", ignoreCase = true)) listOf(inCamera, inPictures) else listOf(inPictures, inCamera)
    return DocumentsContract.buildDocumentUri(storage, "$MAIN_STORAGE:${likely.firstOrNull(isThere) ?: likely.first()}")
  }

  fun isRight(tree: Uri): Boolean =
    tree.authority == storage && pathOf(tree).substringAfterLast('/').equals(NAME, ignoreCase = true)

  fun pathOf(tree: Uri): String = DocumentsContract.getTreeDocumentId(tree).substringAfter(':')

  fun canBeRead(tree: Uri): Boolean = try {
    resolver.query(childrenOf(tree), arrayOf(Columns.COLUMN_DOCUMENT_ID), null, null, null)?.close()
    true
  } catch (_: SecurityException) {
    false
  }

  fun read(tree: Uri, since: Long): List<Picture> =
    resolver.query(childrenOf(tree), columns, null, null, null)?.use { rows ->
      buildList {
        while (rows.moveToNext()) rows.toScreenshot()?.takeIf { it.takenAt >= since }?.let(::add)
      }
    }.orEmpty()

  fun uriOf(tree: Uri, screenshot: Picture): Uri =
    DocumentsContract.buildDocumentUriUsingTree(tree, screenshot.id)

  private fun childrenOf(tree: Uri): Uri =
    DocumentsContract.buildChildDocumentsUriUsingTree(tree, DocumentsContract.getTreeDocumentId(tree))

  private fun Cursor.toScreenshot(): Picture? {
    val name = getString(1) ?: return null
    val isPicture = getString(2)?.startsWith("image/") == true
    val isUnfinished = name.startsWith('.')
    if (!isPicture || isUnfinished || getLong(3) == 0L) return null
    return Picture(getString(0), name, size = getLong(3), takenAt = getLong(4))
  }
}
