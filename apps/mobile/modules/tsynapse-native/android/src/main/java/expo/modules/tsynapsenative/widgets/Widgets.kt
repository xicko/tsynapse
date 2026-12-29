package expo.modules.tsynapsenative.widgets

import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Context
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.schedule.WorkSchedule
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import org.json.JSONObject

private const val WHILE_IT_BEGINS = 15_000L
private const val BEGINNING = 120_000L

internal class Widgets(
  private val context: Context,
  private val settings: ServiceSettings,
  private val hub: HubLink,
  private val schedule: WorkSchedule,
  private val opensTheApp: () -> Boolean,
  private val now: () -> Long = System::currentTimeMillis,
) {
  private val manager: AppWidgetManager? = AppWidgetManager.getInstance(context)
  private val refreshing = Mutex()
  val choices = WidgetChoices(settings)

  val canBeAdded: Boolean
    get() = manager?.isRequestPinAppWidgetSupported == true

  fun add(kind: String): Boolean {
    val source = WidgetSource.entries.find { it.kind == kind } ?: return false
    return manager?.requestPinAppWidget(ComponentName(context, providerOf(source)), null, null) == true
  }

  val showsAgents: Boolean
    get() = isUsed(WidgetSource.AGENTS)

  fun refreshSoon() {
    if (WidgetSource.entries.any(::isUsed)) schedule.refreshWidgets()
  }

  suspend fun refreshNow(): Boolean {
    val answered = fetchAll()
    untilNextChange()?.let(schedule::refreshWidgetsLater)
    return answered
  }

  suspend fun devicesToChoose(): WidgetState {
    val hubUrl = settings.hubUrl ?: return WidgetState.NoHub
    val hasNone = saved(WidgetSource.DEVICES)?.devices().isNullOrEmpty()
    if (hasNone) refreshing.withLock { fetch(hubUrl, WidgetSource.DEVICES) }
    return WidgetState.Known(saved(WidgetSource.DEVICES))
  }

  private suspend fun fetchAll(): Boolean = refreshing.withLock {
    val hubUrl = settings.hubUrl
    val answered = hubUrl == null || WidgetSource.entries.filter(::isUsed).map { fetch(hubUrl, it) }.all { it }
    paint()
    answered
  }

  @Synchronized
  fun paint() {
    val painter = WidgetPainter(context, opensTheApp, now)
    WidgetSource.entries.forEach { source ->
      val state = if (settings.hubUrl == null) WidgetState.NoHub else WidgetState.Known(saved(source))
      idsOf(source).forEach { id -> painter.paint(source, state, id) }
    }
  }

  fun showRunning(commandId: String) {
    val hubUrl = settings.hubUrl ?: return
    val listing = saved(WidgetSource.COMMANDS)?.withRunning(commandId, timestamp(now())) ?: return
    settings.rememberListing(hubUrl, WidgetSource.COMMANDS.setting, listing.toJson())
    paint()
  }

  fun untilNextChange(): Long? = listOfNotNull(untilARequestExpires(), untilACommandMayHaveEnded()).minOrNull()

  private fun untilARequestExpires(): Long? {
    if (!isUsed(WidgetSource.REQUESTS)) return null
    val firstToExpire = saved(WidgetSource.REQUESTS)?.requests(now())?.firstOrNull() ?: return null
    return firstToExpire.expiresAt - now() + 1_000
  }

  private fun untilACommandMayHaveEnded(): Long? {
    if (!isUsed(WidgetSource.COMMANDS)) return null
    val hasJustBegun = saved(WidgetSource.COMMANDS)?.commands().orEmpty().any { it.isRunning && now() - (it.ranAt ?: 0) < BEGINNING }
    return WHILE_IT_BEGINS.takeIf { hasJustBegun }
  }

  private suspend fun fetch(hubUrl: String, source: WidgetSource): Boolean {
    val listing = hub.read(hubUrl, source.path, source.query, whenMissing = JSONObject())?.let { source.take(it, now()) }
      ?: saved(source)?.copy(missed = true)
      ?: Listing(takenAt = 0, items = emptyList(), missed = true)
    settings.rememberListing(hubUrl, source.setting, listing.toJson())
    return !listing.missed
  }

  private fun saved(source: WidgetSource): Listing? = settings.listing(source.setting)?.let(Listing::read)

  private fun WidgetPainter.paint(source: WidgetSource, state: WidgetState, id: Int) {
    val manager = manager ?: return
    val chosen = choices.of(id)
    val views = manager.getAppWidgetOptions(id).paintedFor { size ->
      when (source) {
        WidgetSource.DEVICES -> devices(state, size, chosen)
        WidgetSource.AGENTS -> agents(state, size)
        WidgetSource.REQUESTS -> requests(state, size)
        WidgetSource.COMMANDS -> commands(state, size)
      }
    }
    manager.updateAppWidget(id, views)
  }

  private fun isUsed(source: WidgetSource) = idsOf(source).isNotEmpty()

  private fun idsOf(source: WidgetSource): IntArray =
    manager?.getAppWidgetIds(ComponentName(context, providerOf(source))) ?: IntArray(0)
}
