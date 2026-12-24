package expo.modules.tsynapsenative.testing

import android.content.ContentProvider
import android.content.ContentUris
import android.content.ContentValues
import android.database.Cursor
import android.database.MatrixCursor
import android.net.Uri
import android.os.ParcelFileDescriptor
import android.provider.MediaStore.MediaColumns
import org.robolectric.Robolectric
import java.io.File
import java.io.FileNotFoundException
import java.util.concurrent.ConcurrentHashMap

internal class FakeMediaStore : ContentProvider() {
  class Entry(val folder: String, val name: String, val type: String, val file: File, @Volatile var isPending: Boolean) {
    val content: ByteArray
      get() = file.readBytes()
  }

  private val byUri = ConcurrentHashMap<Uri, Entry>()

  @Volatile
  var refuses: (ContentValues) -> Boolean = { false }

  @Volatile
  var isFull = false

  val entries: List<Entry>
    get() = byUri.values.toList()

  val shown: Map<String, Entry>
    get() = entries.filterNot { it.isPending }.associateBy { "${it.folder}/${it.name}" }

  fun forget(name: String) {
    byUri.entries.removeIf { it.value.name == name }
  }

  override fun onCreate() = true

  override fun insert(uri: Uri, values: ContentValues?): Uri {
    val entry = checkNotNull(values)
    check(!refuses(entry)) { "Failed to build unique file" }
    val created = ContentUris.withAppendedId(uri, byUri.size + 1L)
    byUri[created] = Entry(
      folder = entry.getAsString(MediaColumns.RELATIVE_PATH),
      name = entry.getAsString(MediaColumns.DISPLAY_NAME),
      type = entry.getAsString(MediaColumns.MIME_TYPE),
      file = File.createTempFile("saved", null).apply { deleteOnExit() },
      isPending = entry.getAsInteger(MediaColumns.IS_PENDING) == 1,
    )
    return created
  }

  override fun update(uri: Uri, values: ContentValues?, selection: String?, selectionArgs: Array<out String>?): Int {
    val entry = byUri[uri] ?: return 0
    values?.getAsInteger(MediaColumns.IS_PENDING)?.let { entry.isPending = it == 1 }
    return 1
  }

  override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?): Int =
    if (byUri.remove(uri) == null) 0 else 1

  override fun query(
    uri: Uri,
    projection: Array<out String>?,
    selection: String?,
    selectionArgs: Array<out String>?,
    sortOrder: String?,
  ): Cursor = MatrixCursor(arrayOf(MediaColumns._ID)).apply {
    if (byUri.containsKey(uri)) addRow(arrayOf(ContentUris.parseId(uri)))
  }

  override fun getType(uri: Uri): String? = byUri[uri]?.type

  override fun openFile(uri: Uri, mode: String): ParcelFileDescriptor {
    val entry = byUri[uri]?.takeUnless { isFull } ?: throw FileNotFoundException()
    return ParcelFileDescriptor.open(entry.file, ParcelFileDescriptor.parseMode(mode))
  }

  companion object {
    fun install(): FakeMediaStore = Robolectric.setupContentProvider(FakeMediaStore::class.java, "media")
  }
}
