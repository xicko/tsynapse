package expo.modules.tsynapsenative.widgets

import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Context
import android.os.Build
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

internal class Widgets(
  private val context: Context,
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val manager: AppWidgetManager? = AppWidgetManager.getInstance(context)
  private val painter = WidgetPainter(context, now)
  private val refreshing = Mutex()

  val areUsed: Boolean
    get() = Source.entries.any(::isUsed)

  val canBeAdded: Boolean
    get() = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && manager?.isRequestPinAppWidgetSupported == true

  fun add(kind: String): Boolean {
    val source = Source.entries.find { it.kind == kind } ?: return false
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O || manager == null) return false
    return manager.requestPinAppWidget(ComponentName(context, providerOf(source)), null, null)
  }

  suspend fun refresh(): Boolean = refreshing.withLock {
    val hubUrl = settings.hubUrl
    val answered = hubUrl == null || Source.entries.filter(::isUsed).map { fetch(hubUrl, it) }.all { it }
    paint()
    answered
  }

  @Synchronized
  fun paint() = Source.entries.forEach { source ->
    val state = if (settings.hubUrl == null) WidgetState.NoHub else WidgetState.Known(saved(source))
    idsOf(source).forEach { id -> paint(source, state, id) }
  }

  fun untilNextChange(): Long? {
    if (!isUsed(Source.REQUESTS)) return null
    val firstToExpire = saved(Source.REQUESTS)?.requests(now())?.firstOrNull() ?: return null
    return firstToExpire.expiresAt - now() + 1_000
  }

  private suspend fun fetch(hubUrl: String, source: Source): Boolean {
    val listing = hub.read(hubUrl, source.path, source.query)?.let { source.take(it, now()) }
      ?: saved(source)?.copy(missed = true)
      ?: Listing(takenAt = 0, items = emptyList(), missed = true)
    settings.rememberListing(hubUrl, source.setting, listing.toJson())
    return !listing.missed
  }

  private fun saved(source: Source): Listing? = settings.listing(source.setting)?.let(Listing::read)

  private fun paint(source: Source, state: WidgetState, id: Int) {
    val manager = manager ?: return
    val views = manager.getAppWidgetOptions(id).paintedFor { height ->
      when (source) {
        Source.DEVICES -> painter.devices(state, height)
        Source.REQUESTS -> painter.requests(state, height)
      }
    }
    manager.updateAppWidget(id, views)
  }

  private fun isUsed(source: Source) = idsOf(source).isNotEmpty()

  private fun idsOf(source: Source): IntArray =
    manager?.getAppWidgetIds(ComponentName(context, providerOf(source))) ?: IntArray(0)
}
