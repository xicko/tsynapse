package expo.modules.tsynapsenative.share

import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import androidx.core.content.pm.ShortcutInfoCompat
import androidx.core.content.pm.ShortcutManagerCompat
import androidx.core.graphics.drawable.IconCompat
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.storage.ServiceSettings
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.security.SecureRandom

private const val CATEGORY = "expo.modules.tsynapsenative.SEND_FILES"
private const val FILES_PAGE = "tsynapse://storage"
private const val MOST_TARGETS = 8
private const val TOKEN_BYTES = 16

internal data class ShareTarget(val id: String, val name: String, val isPhone: Boolean)

private data class Published(val token: String, val target: ShareTarget)

internal class ShareTargets(
  private val context: Context,
  private val settings: ServiceSettings,
  private val areShown: Boolean = Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q,
) {
  @Synchronized
  fun replace(targets: List<ShareTarget>) {
    if (!areShown) return
    val known = published()
    val others = shortcuts().count { !it.isShareTarget }
    val room = ShortcutManagerCompat.getMaxShortcutCountPerActivity(context) - others
    val most = room.coerceIn(1, MOST_TARGETS)
    val next = targets.take(most).map { target ->
      Published(known.find { it.target.id == target.id }?.token ?: newToken(), target)
    }
    if (next == known && shownTokens() == next.map { it.token }.toSet()) return
    settings.shareTargets = write(next)
    show(next)
  }

  @Synchronized
  fun clear() {
    if (!areShown) return
    settings.shareTargets = null
    show(emptyList())
  }

  fun find(token: String): ShareTarget? = published().find { it.token == token }?.target

  private fun shortcuts(): List<ShortcutInfoCompat> = ShortcutManagerCompat.getDynamicShortcuts(context)

  private val ShortcutInfoCompat.isShareTarget: Boolean
    get() = CATEGORY in categories.orEmpty()

  private fun shownTokens(): Set<String> = shortcuts().filter { it.isShareTarget }.map { it.id }.toSet()

  private fun show(targets: List<Published>) {
    try {
      val gone = shownTokens() - targets.map { it.token }.toSet()
      if (gone.isNotEmpty()) ShortcutManagerCompat.removeLongLivedShortcuts(context, gone.toList())
      if (targets.isNotEmpty()) ShortcutManagerCompat.addDynamicShortcuts(context, targets.mapIndexed(::shortcutOf))
    } catch (failure: RuntimeException) {
      logFailure("showing where files can be sent", failure)
    }
  }

  private fun shortcutOf(rank: Int, published: Published): ShortcutInfoCompat {
    val openFiles = Intent(Intent.ACTION_VIEW, Uri.parse(FILES_PAGE)).setPackage(context.packageName)
    val icon = if (published.target.isPhone) R.drawable.tsynapse_target_phone else R.drawable.tsynapse_target_computer
    return ShortcutInfoCompat.Builder(context, published.token)
      .setShortLabel(published.target.name.ifBlank { context.getString(R.string.tsynapse_share_target) })
      .setIcon(IconCompat.createWithResource(context, icon))
      .setCategories(setOf(CATEGORY))
      .setIntent(openFiles)
      .setLongLived(true)
      .setRank(rank)
      .build()
  }

  private fun newToken(): String =
    ByteArray(TOKEN_BYTES).also(SecureRandom()::nextBytes).joinToString("") { "%02x".format(it) }

  private fun write(targets: List<Published>): String = JSONArray(
    targets.map { (token, target) ->
      JSONObject().put("token", token).put("id", target.id).put("name", target.name).put("isPhone", target.isPhone)
    },
  ).toString()

  private fun published(): List<Published> = try {
    val saved = JSONArray(settings.shareTargets ?: "[]")
    List(saved.length()) { index ->
      val entry = saved.getJSONObject(index)
      val target = ShareTarget(entry.getString("id"), entry.getString("name"), entry.getBoolean("isPhone"))
      Published(entry.getString("token"), target)
    }
  } catch (failure: JSONException) {
    logFailure("reading where files can be sent", failure)
    emptyList()
  }
}
