package expo.modules.tsynapsenative.clipboard

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.HubReply
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.PushedMessage
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.util.concurrent.TimeUnit

private const val NOTICE = "clipboard"
private val tooOld = TimeUnit.MINUTES.toMillis(10)

internal class Arrivals(
  private val context: Context,
  private val settings: ServiceSettings,
  private val api: ClipApi,
  private val pictures: CopiedPictures,
  private val waysToSend: WaysToSend,
  private val followNetwork: () -> Unit,
  private val beforeWriting: () -> Unit,
  val lookSoon: () -> Unit,
) {
  private val turn = Mutex()

  @Volatile
  private var missedTheHub = false

  suspend fun look(): Boolean = turn.withLock {
    val latest = if (settings.hubUrl != null && settings.takesCopies) api.latest() else null
    val taken = if (latest is HubReply.Given) take(latest.value) else latest
    missedTheHub = taken == HubReply.Away
    if (missedTheHub) followNetwork()
    !missedTheHub
  }

  fun tailnetCameUp() {
    if (missedTheHub) lookSoon()
  }

  private suspend fun take(latest: Clip): HubReply<ClipData>? {
    waysToSend.offer(isShared = true)
    if (!isWanted(latest)) return null
    val content = when (latest.picture) {
      null -> HubReply.Given(ClipData.newPlainText(context.getString(R.string.tsynapse_arrival_label), latest.text))
      else -> pictures.load(latest.id, latest.picture)
    }
    if (content is HubReply.Given && settings.takesCopies) put(latest.id, content.value)
    return content
  }

  private fun put(id: String, content: ClipData) {
    beforeWriting()
    context.getSystemService(ClipboardManager::class.java).setPrimaryClip(content.markAsArrived())
    settings.lastArrival = id
    pictures.dropAllBut(id)
    tellOnce()
  }

  private fun isWanted(clip: Clip): Boolean = settings.takesCopies &&
    !clip.isSensitive &&
    clip.deviceId != settings.deviceId &&
    clip.ageMillis < tooOld &&
    clip.id != settings.lastArrival

  private fun tellOnce() {
    if (settings.hasToldAboutArrivals) return
    settings.hasToldAboutArrivals = true
    MessageShade(context).show(
      PushedMessage(
        key = NOTICE,
        id = null,
        title = context.getString(R.string.tsynapse_arrival_title),
        body = context.getString(R.string.tsynapse_arrival_text),
        channel = Channels.DEFAULT,
        data = mapOf("category" to NOTICE),
      ),
    )
  }
}
