package expo.modules.tsynapsenative.mirror

import android.app.Notification
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationCompat.Action
import androidx.core.app.RemoteInput
import org.json.JSONArray
import org.json.JSONObject

private const val MOST_BUTTONS = 5
private const val LONGEST_BUTTON = 100

private val harmlessActions = setOf(
  Action.SEMANTIC_ACTION_MARK_AS_READ,
  Action.SEMANTIC_ACTION_MARK_AS_UNREAD,
  Action.SEMANTIC_ACTION_ARCHIVE,
  Action.SEMANTIC_ACTION_MUTE,
  Action.SEMANTIC_ACTION_UNMUTE,
)

internal data class OfferedButton(val title: String, val isHarmless: Boolean)

internal data class OfferedActions(val isAnswerable: Boolean, val buttons: List<OfferedButton>) {
  fun addTo(json: JSONObject): JSONObject {
    if (isAnswerable) json.put("answerable", true)
    if (buttons.isNotEmpty()) json.put("buttons", JSONArray(buttons.map { it.toJson() }))
    return json
  }

  companion object {
    val none = OfferedActions(isAnswerable = false, buttons = emptyList())
  }
}

private fun OfferedButton.toJson(): JSONObject {
  val json = JSONObject().put("title", title)
  return if (isHarmless) json.put("harmless", true) else json
}

internal fun readOffer(notification: Notification): OfferedActions = OfferedActions(
  isAnswerable = answerAction(notification) != null,
  buttons = pressable(notification)
    .map { OfferedButton(it.name, it.semanticAction in harmlessActions) }
    .distinctBy { it.title }
    .take(MOST_BUTTONS),
)

internal fun answerAction(notification: Notification): Action? =
  usable(notification).firstOrNull { it.answerField != null }

internal fun buttonAction(notification: Notification, title: String): Action? =
  pressable(notification).firstOrNull { it.name == title }

internal val Action.answerField: RemoteInput?
  get() = remoteInputs?.firstOrNull { it.allowFreeFormInput && !it.isDataOnly }

private val Action.name: String
  get() = title?.toString()?.trim().orEmpty()

private fun pressable(notification: Notification): List<Action> = usable(notification)
  .filter { it.remoteInputs.isNullOrEmpty() && it.name.isNotEmpty() }
  .filter { it.name.codePointCount(0, it.name.length) <= LONGEST_BUTTON }

private fun usable(notification: Notification): List<Action> {
  val visible = List(NotificationCompat.getActionCount(notification)) { NotificationCompat.getAction(notification, it) }
  val hidden = NotificationCompat.getInvisibleActions(notification)
  val onWatches = NotificationCompat.WearableExtender(notification).actions
  return (visible + hidden + onWatches).filterNotNull().filter { it.worksFromElsewhere }
}

private val Action.worksFromElsewhere: Boolean
  get() {
    val intent = actionIntent ?: return false
    val opensScreen = Build.VERSION.SDK_INT >= Build.VERSION_CODES.S && intent.isActivity
    return !isAuthenticationRequired && !opensScreen
  }
