package expo.modules.tsynapsenative.share

import android.content.ContentResolver
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import androidx.core.content.IntentCompat
import androidx.core.content.pm.ShortcutManagerCompat
import expo.modules.tsynapsenative.logFailure

private const val MOST_FILES = 100
private const val LONGEST_TEXT = 100_000

internal data class Shared(
  val files: List<Uri>,
  val refused: Int,
  val text: String?,
  val targetToken: String? = null,
)

private val Intent.isShare: Boolean
  get() = action == Intent.ACTION_SEND || action == Intent.ACTION_SEND_MULTIPLE

internal fun takeShared(context: Context, intent: Intent?): Shared? {
  if (intent == null || !intent.isShare) return null
  if (intent.flags and Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY != 0) return null
  return try {
    read(context, intent)
  } catch (failure: RuntimeException) {
    logFailure("reading what another app shares", failure)
    null
  } finally {
    intent.action = Intent.ACTION_MAIN
    intent.replaceExtras(Bundle())
  }
}

private fun read(context: Context, intent: Intent): Shared? {
  val offered = filesOf(intent)
  val files = offered.filter { mayRead(context, it) }.take(MOST_FILES)
  if (offered.isNotEmpty()) {
    val targetToken = intent.getStringExtra(ShortcutManagerCompat.EXTRA_SHORTCUT_ID)
    return Shared(files, offered.size - files.size, joined(wordsOf(intent)), targetToken)
  }
  return joined(titleOf(intent), wordsOf(intent))?.let { Shared(emptyList(), 0, it) }
}

private fun filesOf(intent: Intent): List<Uri> = if (intent.action == Intent.ACTION_SEND) {
  listOfNotNull(IntentCompat.getParcelableExtra(intent, Intent.EXTRA_STREAM, Uri::class.java))
} else {
  IntentCompat.getParcelableArrayListExtra(intent, Intent.EXTRA_STREAM, Uri::class.java).orEmpty().distinct()
}

private fun wordsOf(intent: Intent): String = trimmed(intent, Intent.EXTRA_TEXT)

private fun titleOf(intent: Intent): String =
  trimmed(intent, Intent.EXTRA_SUBJECT).takeUnless { it in wordsOf(intent) }.orEmpty()

private fun trimmed(intent: Intent, name: String): String =
  intent.getCharSequenceExtra(name)?.toString()?.trim().orEmpty()

private fun joined(vararg lines: String): String? =
  lines.filter(String::isNotEmpty).joinToString("\n").take(LONGEST_TEXT).ifEmpty { null }

private fun mayRead(context: Context, uri: Uri): Boolean {
  val authority = uri.authority?.substringAfterLast('@') ?: return false
  if (uri.scheme != ContentResolver.SCHEME_CONTENT) return false
  return context.packageManager.resolveContentProvider(authority, 0)?.packageName != context.packageName
}
