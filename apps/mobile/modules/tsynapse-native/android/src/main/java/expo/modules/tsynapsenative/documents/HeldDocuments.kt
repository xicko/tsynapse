package expo.modules.tsynapsenative.documents

import android.net.Uri

internal class HeldDocuments(
  private val documents: Documents,
  private val isWaiting: (String) -> Boolean,
) {
  private val inHand = mutableListOf<Uri>()

  @Synchronized
  fun take(uri: Uri): Boolean {
    val lasts = isUsed(uri) || documents.keepAccess(uri)
    if (lasts) inHand += uri
    return lasts
  }

  @Synchronized
  fun putDown(uri: Uri) {
    if (inHand.remove(uri)) giveBackUnlessUsed(uri)
  }

  @Synchronized
  fun giveBackUnlessUsed(uri: Uri) {
    if (!isUsed(uri)) documents.giveAccessBack(uri)
  }

  @Synchronized
  fun giveBackUnused() = documents.accessible().filterNot(::isUsed).forEach(documents::giveAccessBack)

  private fun isUsed(uri: Uri) = uri in inHand || isWaiting(uri.toString())
}
