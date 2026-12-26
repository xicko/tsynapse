package expo.modules.tsynapsenative.share

import android.content.Context
import android.provider.Settings
import androidx.core.content.pm.ShortcutManagerCompat
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.records.Field
import expo.modules.kotlin.records.Record
import expo.modules.tsynapsenative.Services
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.util.concurrent.ConcurrentLinkedQueue

private const val SHARED = "onShared"

internal class ShareTargetRecord : Record {
  @Field val id: String = ""

  @Field val name: String = ""

  @Field val isPhone: Boolean = false

  fun toTarget() = ShareTarget(id, name, isPhone)
}

class ShareModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val waiting = ConcurrentLinkedQueue<Shared>()

  override fun definition() = ModuleDefinition {
    Name("TsynapseShare")

    Events(SHARED)

    OnNewIntent { intent ->
      takeShared(context, intent)?.let {
        waiting += it
        sendEvent(SHARED)
      }
    }

    AsyncFunction("setTargets") Coroutine { targets: List<ShareTargetRecord> ->
      withContext(Dispatchers.IO) { Services.of(context).shareTargets.replace(targets.map { it.toTarget() }) }
    }

    AsyncFunction("take") Coroutine { ->
      (startedTheApp() ?: waiting.poll())?.let { withContext(Dispatchers.IO) { describe(it) } }
    }
  }

  private fun startedTheApp(): Shared? {
    val activity = appContext.currentActivity ?: return null
    val shared = takeShared(context, activity.intent) ?: return null
    val starts = Settings.Global.getInt(context.contentResolver, Settings.Global.BOOT_COUNT, 0)
    val isNew = Services.of(context).settings.rememberShare("$starts ${activity.taskId} ${shared.hashCode()}")
    return shared.takeIf { isNew }
  }

  private fun targetOf(shared: Shared): ShareTarget? {
    val token = shared.targetToken ?: return null
    val target = Services.of(context).shareTargets.find(token) ?: return null
    ShortcutManagerCompat.reportShortcutUsed(context, token)
    return target
  }

  private fun ShareTarget.toMap() = mapOf("id" to id, "name" to name, "isPhone" to isPhone)

  private fun describe(shared: Shared): Map<String, Any?> {
    val files = shared.files.mapNotNull(Services.of(context).transfers.held::pickUp)
    return mapOf(
      "files" to files,
      "leftOut" to shared.refused + shared.files.size - files.size,
      "title" to shared.title,
      "text" to shared.text,
      "isCut" to shared.isCut,
      "target" to targetOf(shared)?.toMap(),
    )
  }
}
