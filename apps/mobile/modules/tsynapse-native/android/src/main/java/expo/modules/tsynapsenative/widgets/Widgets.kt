package expo.modules.tsynapsenative.widgets

import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Context
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock

private const val WHILE_IT_BEGINS = 15_000L
private const val BEGINNING = 120_000L

internal class Widgets(
  private val context: Context,
  private val settings: ServiceSettings,
  private val hub: HubLink,
  opensTheApp: () -> Boolean,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val manager: AppWidgetManager? = AppWidgetManager.getInstance(context)
  private val painter = WidgetPainter(context, opensTheApp, now)
  private val refreshing = Mutex()

  val areUsed: Boolean
    get() = Source.entries.any(::isUsed)

  val canBeAdded: Boolean
    get() = manager?.isRequestPinAppWidgetSupported == true

  fun add(kind: String): Boolean {
    val source = Source.entries.find { it.kind == kind } ?: return false
    return manager?.requestPinAppWidget(ComponentName(context, providerOf(source)), null, null) == true
  }

  suspend fun refresh(): Boolean = refreshing.withLock {
    val hubUrl = settings.hubUrl
    val answered = hubUrl == null || Source.entries.filter(::isUsed).map { fetch(hubUrl, it) }.all { it }
    paint()
    answered
  }

  @Synchronized
  fun paint() {
    val painter = WidgetPainter(context, now)
    Source.entries.forEach { source ->
      val state = if (settings.hubUrl == null) WidgetState.NoHub else WidgetState.Known(saved(source))
      idsOf(source).forEach { id -> painter.paint(source, state, id) }
    }
  }

  fun showRunning(commandId: String) {
    val hubUrl = settings.hubUrl ?: return
    val listing = saved(Source.COMMANDS)?.withRunning(commandId, timestamp(now())) ?: return
    settings.rememberListing(hubUrl, Source.COMMANDS.setting, listing.toJson())
    paint()
  }

  fun untilNextChange(): Long? = listOfNotNull(untilARequestExpires(), untilACommandMayHaveEnded()).minOrNull()

  private fun untilARequestExpires(): Long? {
    if (!isUsed(Source.REQUESTS)) return null
    val firstToExpire = saved(Source.REQUESTS)?.requests(now())?.firstOrNull() ?: return null
    return firstToExpire.expiresAt - now() + 1_000
  }

  private fun untilACommandMayHaveEnded(): Long? {
    if (!isUsed(Source.COMMANDS)) return null
    val hasJustBegun = saved(Source.COMMANDS)?.commands().orEmpty().any { it.isRunning && now() - (it.ranAt ?: 0) < BEGINNING }
    return WHILE_IT_BEGINS.takeIf { hasJustBegun }
  }

  private suspend fun fetch(hubUrl: String, source: Source): Boolean {
    val listing = hub.read(hubUrl, source.path, source.query)?.let { source.take(it, now()) }
      ?: saved(source)?.copy(missed = true)
      ?: Listing(takenAt = 0, items = emptyList(), missed = true)
    settings.rememberListing(hubUrl, source.setting, listing.toJson())
    return !listing.missed
  }

  private fun saved(source: Source): Listing? = settings.listing(source.setting)?.let(Listing::read)

  private fun WidgetPainter.paint(source: Source, state: WidgetState, id: Int) {
    val manager = manager ?: return
    val views = manager.getAppWidgetOptions(id).paintedFor { height ->
      when (source) {
        Source.DEVICES -> painter.devices(state, height)
        Source.REQUESTS -> painter.requests(state, height)
        Source.COMMANDS -> painter.commands(state, height)
      }
    }
    manager.updateAppWidget(id, views)
  }

  private fun isUsed(source: Source) = idsOf(source).isNotEmpty()

  private fun idsOf(source: Source): IntArray =
    manager?.getAppWidgetIds(ComponentName(context, providerOf(source))) ?: IntArray(0)
}
