package expo.modules.tsynapsenative.bubble

import android.content.Context
import android.content.Intent
import androidx.core.app.Person
import androidx.core.content.LocusIdCompat
import androidx.core.content.pm.ShortcutInfoCompat
import androidx.core.content.pm.ShortcutManagerCompat
import androidx.core.graphics.drawable.IconCompat
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.push.openedAt

private const val CATEGORY = "expo.modules.tsynapsenative.AGENT_SESSION"

internal fun shortcutIdOf(sessionId: String) = "session:$sessionId"

internal fun personOf(session: BubbledSession, icon: IconCompat): Person = Person.Builder()
  .setKey(shortcutIdOf(session.id))
  .setName(session.title)
  .setIcon(icon)
  .setBot(true)
  .build()

internal class SessionShortcuts(private val context: Context) {
  val sessionIds: List<String>
    get() = ShortcutManagerCompat.getDynamicShortcuts(context)
      .filter { CATEGORY in it.categories.orEmpty() }
      .map { it.id.removePrefix(shortcutIdOf("")) }

  fun show(session: BubbledSession) {
    val open = openedAt(context, dataOf(session.id))?.setAction(Intent.ACTION_VIEW) ?: return
    val icon = iconOf(context, session)
    val shortcut = ShortcutInfoCompat.Builder(context, shortcutIdOf(session.id))
      .setShortLabel(session.title)
      .setIcon(icon)
      .setPerson(personOf(session, icon))
      .setLocusId(LocusIdCompat(shortcutIdOf(session.id)))
      .setCategories(setOf(CATEGORY))
      .setIntent(open)
      .setLongLived(true)
      .build()
    try {
      ShortcutManagerCompat.pushDynamicShortcut(context, shortcut)
    } catch (failure: RuntimeException) {
      logFailure("adding the shortcut of a session", failure)
    }
  }

  fun remove(sessionId: String) {
    try {
      ShortcutManagerCompat.removeLongLivedShortcuts(context, listOf(shortcutIdOf(sessionId)))
    } catch (failure: RuntimeException) {
      logFailure("removing the shortcut of a session", failure)
    }
  }
}

internal fun dataOf(sessionId: String, approvalId: String? = null): Map<String, String> = buildMap {
  put("category", "agents")
  put("sessionId", sessionId)
  approvalId?.let { put("approvalId", it) }
}
