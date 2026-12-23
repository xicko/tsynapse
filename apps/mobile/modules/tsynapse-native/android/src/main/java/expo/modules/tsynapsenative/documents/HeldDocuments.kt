package expo.modules.tsynapsenative.documents

import android.net.Uri

internal class HeldDocuments(
  private val documents: Documents,
  private val isWaiting: (String) -> Boolean,
) {
  private val inHand = mutableMapOf<Uri, Int>()

  fun pickUp(uri: Uri): Map<String, Any?>? {
    val lasts = take(uri)
    val document = documents.describe(uri)
    if (document == null) putDown(uri)
    return document?.toMap(lasts)
  }

  fun pickUpFolder(tree: Uri, read: () -> List<FileInFolder>): List<Map<String, Any?>> {
    val lasts = take(tree)
    try {
      return read().map { found ->
        if (lasts) take(found.document.uri)
        found.document.toMap(lasts) + ("folder" to found.folder)
      }
    } finally {
      putDown(tree)
    }
  }

  @Synchronized
  fun take(uri: Uri): Boolean {
    val grant = documents.grantFor(uri)
    val lasts = isUsed(grant) || documents.keepAccess(grant)
    if (lasts) inHand.merge(grant, 1, Int::plus)
    return lasts
  }

  @Synchronized
  fun putDown(uri: Uri) {
    val grant = documents.grantFor(uri)
    val held = inHand[grant] ?: return
    if (held > 1) {
      inHand[grant] = held - 1
      return
    }
    inHand.remove(grant)
    giveBackUnlessUsed(grant)
  }

  @Synchronized
  fun giveBackUnlessUsed(uri: Uri) {
    val grant = documents.grantFor(uri)
    if (!isUsed(grant)) documents.giveAccessBack(grant)
  }

  @Synchronized
  fun giveBackUnused() = documents.accessible().filterNot(::isUsed).forEach(documents::giveAccessBack)

  private fun isUsed(grant: Uri) = grant in inHand || isWaiting(grant.toString())

  private fun Document.toMap(lasts: Boolean): Map<String, Any?> = mapOf(
    "uri" to uri.toString(),
    "name" to name,
    "mediaType" to mediaType,
    "sizeBytes" to size,
    "modifiedAt" to modifiedAt,
    "lasts" to lasts,
  )
}
