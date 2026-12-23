package expo.modules.tsynapsenative.documents

import android.content.Context
import android.content.Intent
import android.database.Cursor
import android.net.Uri
import android.os.Build
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract
import android.provider.OpenableColumns
import expo.modules.tsynapsenative.logFailure
import java.io.File
import java.io.FileInputStream
import java.io.FileNotFoundException
import java.io.IOException

private const val COPY_BUFFER = 1 shl 20
private const val SPARE_BYTES = 50L shl 20

internal data class Document(
  val uri: Uri,
  val name: String,
  val mediaType: String?,
  val size: Long,
  val modifiedAt: Long?,
)

internal class NoRoomException : IOException("this phone has no room for a copy")

internal class Documents(
  context: Context,
  private val mostPermissions: Int = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) 500 else 120,
) {
  private val resolver = context.contentResolver

  fun describe(uri: Uri): Document? = try {
    resolver.query(uri, null, null, null, null)?.use { row ->
      if (row.moveToFirst()) read(uri, row) else null
    }
  } catch (failure: RuntimeException) {
    logFailure("asking about a chosen file", failure)
    null
  }

  fun isUnchanged(uri: Uri, size: Long, modifiedAt: Long?): Boolean {
    val now = describe(uri) ?: return false
    return now.size == size && (modifiedAt == null || now.modifiedAt == modifiedAt)
  }

  fun keepAccess(uri: Uri): Boolean {
    if (resolver.persistedUriPermissions.size >= mostPermissions) return false
    return try {
      resolver.takePersistableUriPermission(uri, Intent.FLAG_GRANT_READ_URI_PERMISSION)
      true
    } catch (_: SecurityException) {
      false
    }
  }

  fun giveAccessBack(uri: Uri) = try {
    resolver.releasePersistableUriPermission(uri, Intent.FLAG_GRANT_READ_URI_PERMISSION)
  } catch (failure: SecurityException) {
    logFailure("giving a chosen file back", failure)
  }

  fun giveBackAllBut(kept: Set<Uri>) =
    resolver.persistedUriPermissions
      .filter { it.isReadPermission && !DocumentsContract.isTreeUri(it.uri) && it.uri !in kept }
      .forEach { giveAccessBack(it.uri) }

  fun open(uri: Uri): FileInputStream = try {
    ParcelFileDescriptor.AutoCloseInputStream(descriptorOf(uri))
  } catch (failure: RuntimeException) {
    throw IOException("the chosen file cannot be opened", failure)
  }

  fun copy(uri: Uri, target: File) {
    val size = describe(uri)?.size ?: throw FileNotFoundException("the chosen file is gone")
    val folder = target.absoluteFile.parentFile ?: throw IOException("the copy has no folder")
    folder.mkdirs()
    if (folder.usableSpace < size + SPARE_BYTES) throw NoRoomException()
    try {
      open(uri).use { from -> target.outputStream().use { from.copyTo(it, COPY_BUFFER) } }
    } catch (failure: IOException) {
      target.delete()
      throw failure
    }
  }

  private fun descriptorOf(uri: Uri): ParcelFileDescriptor =
    resolver.openFileDescriptor(uri, "r") ?: throw FileNotFoundException("the chosen file is gone")

  private fun read(uri: Uri, row: Cursor) = Document(
    uri = uri,
    name = row.text(OpenableColumns.DISPLAY_NAME)?.ifBlank { null } ?: uri.lastPathSegment.orEmpty().ifBlank { "file" },
    mediaType = resolver.getType(uri),
    size = row.number(OpenableColumns.SIZE)?.takeIf { it > 0 } ?: measure(uri),
    modifiedAt = row.number(DocumentsContract.Document.COLUMN_LAST_MODIFIED)?.takeIf { it > 0 },
  )

  private fun measure(uri: Uri): Long = try {
    val known = descriptorOf(uri).use { it.statSize }
    if (known >= 0) known else open(uri).use(::count)
  } catch (failure: IOException) {
    logFailure("measuring a chosen file", failure)
    0
  }

  private fun count(content: FileInputStream): Long {
    val buffer = ByteArray(COPY_BUFFER)
    return generateSequence { content.read(buffer).takeIf { it >= 0 } }.sumOf { it.toLong() }
  }

  private fun Cursor.text(column: String): String? =
    getColumnIndex(column).takeIf { it >= 0 && !isNull(it) }?.let(::getString)

  private fun Cursor.number(column: String): Long? =
    getColumnIndex(column).takeIf { it >= 0 && !isNull(it) }?.let(::getLong)
}
