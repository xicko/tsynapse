package expo.modules.tsynapsenative.documents

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.provider.DocumentsContract
import expo.modules.kotlin.activityresult.AppContextActivityResultContract
import java.io.Serializable

internal data class PickRequest(val multiple: Boolean, val startIn: String? = null) : Serializable

internal class FolderPickerContract : AppContextActivityResultContract<PickRequest, Uri?> {
  override fun createIntent(context: Context, input: PickRequest): Intent =
    Intent(Intent.ACTION_OPEN_DOCUMENT_TREE).addFlags(
      Intent.FLAG_GRANT_READ_URI_PERMISSION or
        Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION or
        Intent.FLAG_GRANT_PREFIX_URI_PERMISSION
    ).startingIn(input.startIn)

  override fun parseResult(input: PickRequest, resultCode: Int, intent: Intent?): Uri? =
    intent?.data?.takeIf { resultCode == Activity.RESULT_OK }

  private fun Intent.startingIn(place: String?): Intent {
    if (place == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return this
    return putExtra(DocumentsContract.EXTRA_INITIAL_URI, Uri.parse(place))
  }
}

internal class DocumentPickerContract : AppContextActivityResultContract<PickRequest, List<Uri>> {
  override fun createIntent(context: Context, input: PickRequest): Intent =
    Intent(Intent.ACTION_OPEN_DOCUMENT)
      .addCategory(Intent.CATEGORY_OPENABLE)
      .setType("*/*")
      .putExtra(Intent.EXTRA_ALLOW_MULTIPLE, input.multiple)
      .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION)

  override fun parseResult(input: PickRequest, resultCode: Int, intent: Intent?): List<Uri> {
    if (resultCode != Activity.RESULT_OK || intent == null) return emptyList()
    val several = intent.clipData?.let { clip -> List(clip.itemCount) { clip.getItemAt(it).uri } }
    return (several ?: listOf(intent.data)).filterNotNull().distinct()
  }
}
