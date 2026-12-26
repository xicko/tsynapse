package expo.modules.tsynapsenative.transfers

import android.app.DownloadManager
import android.content.ClipData
import android.content.Intent
import android.net.Uri

private const val ANY_TYPE = "*/*"
private const val SHOWN_NAME = "title"
private const val APP_PACKAGE = "application/vnd.android.package-archive"
private val opensWithoutAsking = setOf("image", "video", "audio")

private const val MOST_OF_A_PAGE = 16L shl 20
private val pageEndings = setOf("html", "htm")

internal data class SavedFile(val uri: Uri, val mediaType: String?, val pageId: String? = null) {
  val type: String
    get() = mediaType ?: ANY_TYPE
}

internal val Transfer.savedFile: SavedFile?
  get() = savedUri?.let { SavedFile(Uri.parse(it), mediaType, pageId) }

private val Transfer.pageId: String?
  get() = fileId.takeIf { name.substringAfterLast('.', "").lowercase() in pageEndings && size in 1..MOST_OF_A_PAGE }

internal fun openIntent(file: SavedFile): Intent {
  if (file.type == APP_PACKAGE) return Intent(DownloadManager.ACTION_VIEW_DOWNLOADS).asNewTask()
  val view = Intent(Intent.ACTION_VIEW)
    .setDataAndType(file.uri, file.type)
    .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
  val hasSurelyAnApp = file.type.substringBefore('/') in opensWithoutAsking
  return (if (hasSurelyAnApp) view else Intent.createChooser(view, null)).asNewTask()
}

internal fun openAddressIntent(address: Uri, mediaType: String, name: String): Intent =
  Intent(Intent.ACTION_VIEW)
    .setDataAndType(address, mediaType)
    .putExtra(SHOWN_NAME, name)
    .asNewTask()

internal fun shareIntent(files: List<SavedFile>): Intent {
  val send = if (files.size == 1) {
    Intent(Intent.ACTION_SEND).putExtra(Intent.EXTRA_STREAM, files.first().uri)
  } else {
    Intent(Intent.ACTION_SEND_MULTIPLE).putParcelableArrayListExtra(Intent.EXTRA_STREAM, ArrayList(files.map { it.uri }))
  }
  val types = files.map { it.type }.distinct()
  send.type = commonType(types)
  send.clipData = ClipData(null, types.toTypedArray(), ClipData.Item(files.first().uri)).apply {
    files.drop(1).forEach { addItem(ClipData.Item(it.uri)) }
  }
  send.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
  return Intent.createChooser(send, null).asNewTask()
}

private fun commonType(types: List<String>): String {
  types.singleOrNull()?.let { return it }
  return types.map { it.substringBefore('/') }.distinct().singleOrNull()?.takeIf { it != "*" }?.let { "$it/*" } ?: ANY_TYPE
}

private fun Intent.asNewTask() = addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
