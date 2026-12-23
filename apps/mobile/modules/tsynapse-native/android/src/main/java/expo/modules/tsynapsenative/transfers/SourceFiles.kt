package expo.modules.tsynapsenative.transfers

import android.content.ContentResolver
import android.net.Uri
import expo.modules.tsynapsenative.documents.ContentReader
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.documents.HeldDocuments
import java.io.File
import java.io.FileInputStream

internal class SourceFiles(private val documents: Documents, private val held: HeldDocuments) {
  fun isUnchanged(source: Source): Boolean {
    val uri = Uri.parse(source.uri)
    if (uri.isDocument) return documents.isUnchanged(uri, source.size, source.modifiedAt)
    return fileOf(uri).let { it.exists() && it.length() == source.size }
  }

  fun read(source: Source) = ContentReader { open(Uri.parse(source.uri)) }

  fun giveBack(source: Source) {
    val uri = Uri.parse(source.uri)
    if (uri.isDocument) held.giveBackUnlessUsed(uri) else fileOf(uri).delete()
  }

  private fun open(uri: Uri): FileInputStream = if (uri.isDocument) documents.open(uri) else fileOf(uri).inputStream()

  private fun fileOf(uri: Uri) = File(uri.path.orEmpty())

  private val Uri.isDocument: Boolean
    get() = scheme == ContentResolver.SCHEME_CONTENT
}
