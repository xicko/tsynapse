package expo.modules.tsynapsenative.documents

import android.content.Context
import android.content.Intent
import android.database.Cursor
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.ParcelFileDescriptor
import android.provider.DocumentsContract
import android.provider.MediaStore
import android.provider.MediaStore.MediaColumns.DATE_MODIFIED
import android.provider.OpenableColumns
import android.system.ErrnoException
import android.system.Os
import androidx.annotation.RequiresApi
import expo.modules.tsynapsenative.logFailure
import java.io.File
import java.io.FileInputStream
import java.io.FileNotFoundException
import java.io.IOException
import java.util.concurrent.TimeUnit.SECONDS

private const val COPY_BUFFER = 1 shl 20
private const val SPARE_BYTES = 50L shl 20

private val providersOfThisPhone = setOf(
  "com.android.externalstorage.documents",
  "com.android.providers.downloads.documents",
  "com.android.providers.media.documents",
)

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
  private val storedHere: Set<String> = providersOfThisPhone,
) {
  private val resolver = context.contentResolver

  fun describe(uri: Uri): Document? = knowing {
    resolver.query(uri, null, null, null, null)
      ?.use { row -> if (row.moveToFirst()) read(uri, row) else null }
      ?.let(::asItIsNow)
  }

  fun describe(uri: Uri, row: Cursor): Document? = knowing { asItIsNow(read(uri, row)) }

  fun grantFor(uri: Uri): Uri {
    if (!DocumentsContract.isTreeUri(uri)) return uri
    return DocumentsContract.buildTreeDocumentUri(uri.authority, DocumentsContract.getTreeDocumentId(uri))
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

  fun accessible(): List<Uri> =
    resolver.persistedUriPermissions
      .filter { it.isReadPermission && !(it.isWritePermission && DocumentsContract.isTreeUri(it.uri)) }
      .map { it.uri }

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

  private fun knowing(ask: () -> Document?): Document? = try {
    ask()
  } catch (failure: RuntimeException) {
    unknown(failure)
  } catch (failure: IOException) {
    unknown(failure)
  }

  private fun unknown(failure: Exception): Document? {
    logFailure("asking about a chosen file", failure)
    return null
  }

  private fun asItIsNow(document: Document): Document =
    if (document.uri.authority in storedHere) asStored(document) else document

  private fun asStored(document: Document): Document = descriptorOf(document.uri).use { file ->
    val size = file.statSize
    if (size < 0) document else document.copy(size = size, modifiedAt = file.modifiedAt() ?: document.modifiedAt)
  }

  private fun ParcelFileDescriptor.modifiedAt(): Long? = try {
    Os.fstat(fileDescriptor).st_mtime.takeIf { it > 0 }?.let(SECONDS::toMillis)
  } catch (failure: ErrnoException) {
    logFailure("asking when a chosen file changed", failure)
    null
  }

  private fun descriptorOf(uri: Uri): ParcelFileDescriptor =
    (if (mayBeConverted(uri)) asItWasTaken(uri) else resolver.openFileDescriptor(uri, "r"))
      ?: throw FileNotFoundException("the chosen file is gone")

  private fun mayBeConverted(uri: Uri): Boolean =
    Build.VERSION.SDK_INT >= Build.VERSION_CODES.S && uri.authority == MediaStore.AUTHORITY

  @RequiresApi(Build.VERSION_CODES.S)
  private fun asItWasTaken(uri: Uri): ParcelFileDescriptor? {
    val options = Bundle().apply { putBoolean(MediaStore.EXTRA_ACCEPT_ORIGINAL_MEDIA_FORMAT, true) }
    return resolver.openTypedAssetFileDescriptor(uri, "*/*", options)?.parcelFileDescriptor
  }

  private fun read(uri: Uri, row: Cursor) = Document(
    uri = uri,
    name = row.text(OpenableColumns.DISPLAY_NAME)?.ifBlank { null } ?: uri.lastPathSegment.orEmpty().ifBlank { "file" },
    mediaType = row.text(DocumentsContract.Document.COLUMN_MIME_TYPE) ?: resolver.getType(uri),
    size = row.number(OpenableColumns.SIZE)?.takeIf { it > 0 } ?: measure(uri),
    modifiedAt = (row.number(DocumentsContract.Document.COLUMN_LAST_MODIFIED) ?: row.number(DATE_MODIFIED)?.let(SECONDS::toMillis))
      ?.takeIf { it > 0 },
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

  companion object {
    fun ofThePhotos(context: Context) = Documents(context, storedHere = setOf(MediaStore.AUTHORITY))
  }
}
