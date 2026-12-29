package expo.modules.tsynapsenative.widgets

import android.content.Context
import android.text.format.DateUtils
import android.util.SizeF
import android.view.View
import android.widget.RemoteViews
import androidx.annotation.StringRes
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.animals.Animals
import expo.modules.tsynapsenative.commands.pageOf
import expo.modules.tsynapsenative.commands.pressIntent
import expo.modules.tsynapsenative.push.openAppIntent

private const val HEADER_HEIGHT = 60f
private const val ROW_HEIGHT = 48f
private const val NOTE_HEIGHT = 32f
private const val AROUND_NOTE = 6f
private const val NOTE_LINE = 17f
private const val WIDE = 220f
private const val TWO_LINES = 37f
private const val AROUND_LINES = 10f

internal sealed interface WidgetState {
  data object NoHub : WidgetState

  data class Known(val listing: Listing?) : WidgetState
}

internal class WidgetPainter(
  private val context: Context,
  private val opensTheApp: () -> Boolean,
  private val now: () -> Long,
) {
  private val animals = Animals(context)

  internal val heightOfTwoLines: Float
    get() = maxOf(ROW_HEIGHT, TWO_LINES * context.resources.configuration.fontScale + AROUND_LINES)

  fun devices(state: WidgetState, size: SizeF, chosen: Set<String>): RemoteViews {
    val all = (state as? WidgetState.Known)?.listing?.devices().orEmpty()
    val devices = all.filter { it.id in chosen }.ifEmpty { all }
    val header = header(state, size, R.string.tsynapse_widget_devices)
    val frame = frame(WidgetSource.DEVICES, header)
    if (devices.isNotEmpty()) {
      val online = devices.count { it.online }
      frame.setTextViewText(R.id.tsynapse_widget_summary, text(R.string.tsynapse_widget_online, online))
    }
    return frame.fill(devices.map(::row), state, size, header, R.string.tsynapse_widget_no_devices)
  }

  fun requests(state: WidgetState, size: SizeF): RemoteViews {
    val requests = (state as? WidgetState.Known)?.listing?.requests(now()).orEmpty()
    val header = header(state, size, R.string.tsynapse_widget_requests)
    val frame = frame(WidgetSource.REQUESTS, header)
    if (requests.isNotEmpty()) {
      frame.setTextViewText(R.id.tsynapse_widget_summary, text(R.string.tsynapse_widget_waiting, requests.size))
    }
    return frame.fill(requests.map(::row), state, size, header, R.string.tsynapse_widget_no_requests)
  }

  fun commands(state: WidgetState, size: SizeF): RemoteViews {
    val commands = (state as? WidgetState.Known)?.listing?.commands().orEmpty()
    val header = header(state, size, R.string.tsynapse_widget_commands)
    val frame = frame(WidgetSource.COMMANDS, header)
    return frame.fill(commands.map(::row), state, size, header, R.string.tsynapse_widget_no_commands)
  }

  internal fun header(state: WidgetState, size: SizeF, @StringRes title: Int, buttons: Int = 1): WidgetHeader {
    val takenAt = (state as? WidgetState.Known)?.listing?.takenAt?.takeIf { it > 0 && widthForWords(size) >= WIDE }
    return WidgetHeader(context, text(title), takenAt?.let(::clock).orEmpty(), size, buttons)
  }

  internal fun frame(source: WidgetSource, header: WidgetHeader): RemoteViews = layout(R.layout.tsynapse_widget).apply {
    setTextViewText(R.id.tsynapse_widget_title, header.title)
    setTextViewText(R.id.tsynapse_widget_time, header.time)
    if (header.time.isEmpty()) setViewVisibility(R.id.tsynapse_widget_time, View.GONE)
    setOnClickPendingIntent(R.id.tsynapse_widget_refresh, refreshIntent(context, source))
    setOnClickPendingIntent(android.R.id.background, openAppIntent(context, "widget-$source", pageOf(source)))
  }

  internal fun RemoteViews.fill(
    rows: List<RemoteViews>,
    state: WidgetState,
    size: SizeF,
    header: WidgetHeader,
    @StringRes nothing: Int,
    rowHeight: Float = ROW_HEIGHT,
    withoutRoom: String? = null,
  ): RemoteViews {
    val problem = problemOf(state)
    val room = size.height - HEADER_HEIGHT
    val withoutNote = (room / rowHeight).toInt().coerceAtLeast(0)
    val withNote = ((room - NOTE_HEIGHT) / rowHeight).toInt().coerceAtLeast(0)
    val needsNoNote = problem == null && (rows.size <= withoutNote || withNote == 0)
    val shown = rows.take(if (needsNoNote) withoutNote else withNote)
    val hidden = rows.size - shown.size
    val note = when {
      problem != null -> problem
      rows.isEmpty() -> text(nothing)
      shown.isEmpty() -> withoutRoom?.takeIf { room >= NOTE_HEIGHT }
      hidden > 0 && !needsNoNote -> text(R.string.tsynapse_widget_more, hidden)
      else -> null
    }
    removeAllViews(R.id.tsynapse_widget_rows)
    shown.forEach { addView(R.id.tsynapse_widget_rows, it) }
    when {
      note == null -> setViewVisibility(R.id.tsynapse_widget_note, View.GONE)

      room < NOTE_HEIGHT -> {
        setViewVisibility(R.id.tsynapse_widget_note, View.GONE)
        header.say(note, this)
      }

      else -> {
        show(R.id.tsynapse_widget_note, note)
        setInt(R.id.tsynapse_widget_note, "setMaxLines", context.linesIn(room - shown.size * rowHeight - AROUND_NOTE, NOTE_LINE))
      }
    }
    return this
  }

  internal fun widthForWords(size: SizeF): Float = size.width / maxOf(1f, context.resources.configuration.fontScale)

  private fun problemOf(state: WidgetState): String? = when (state) {
    WidgetState.NoHub -> text(R.string.tsynapse_widget_no_hub)

    is WidgetState.Known -> when {
      state.listing == null -> text(R.string.tsynapse_widget_loading)
      state.listing.missed -> text(R.string.tsynapse_widget_hub_away)
      state.listing.unknown -> text(R.string.tsynapse_widget_old_hub)
      else -> null
    }
  }

  private fun row(device: DeviceLine): RemoteViews = layout(R.layout.tsynapse_widget_device).apply {
    val charge = device.charge?.takeIf { device.online || !it.isOld(now()) }
    val seen = device.lastSeenAt?.takeUnless { device.online }?.let { text(R.string.tsynapse_widget_seen, clock(it)) }
    val name = if (device.online) R.id.tsynapse_widget_name_online else R.id.tsynapse_widget_name_offline
    show(name, device.name)
    show(if (device.online) R.id.tsynapse_widget_dot_online else R.id.tsynapse_widget_dot_offline)
    animals.of(device.character, isAwake = device.online, device.lastSeenAt)?.let {
      setImageViewBitmap(R.id.tsynapse_widget_animal, it)
      show(R.id.tsynapse_widget_animal)
    }
    seen?.let { show(R.id.tsynapse_widget_seen, it) }
    charge?.let { showCharge(it) }
    val state = text(if (device.online) R.string.tsynapse_widget_is_online else R.string.tsynapse_widget_is_offline)
    val battery = charge?.let { text(wordsFor(it), it.level) }
    setContentDescription(R.id.tsynapse_widget_row, listOfNotNull(device.name, state, seen, battery).joinToString())
    val target = mapOf("category" to "devices", "deviceId" to device.id)
    setOnClickPendingIntent(R.id.tsynapse_widget_row, open("device", device.id, target))
  }

  private fun RemoteViews.showCharge(charge: Charge) {
    val level = if (charge.isLow(now())) R.id.tsynapse_widget_level_low else R.id.tsynapse_widget_level
    show(level, text(R.string.tsynapse_widget_percent, charge.level))
    if (charge.holding) {
      show(R.id.tsynapse_widget_held)
    } else if (charge.charging) {
      show(R.id.tsynapse_widget_charging)
    }
  }

  @StringRes
  private fun wordsFor(charge: Charge): Int = when {
    charge.holding -> R.string.tsynapse_widget_battery_held
    charge.charging -> R.string.tsynapse_widget_battery_charging
    else -> R.string.tsynapse_widget_battery
  }

  private fun row(request: RequestLine): RemoteViews = layout(R.layout.tsynapse_widget_request).apply {
    setTextViewText(R.id.tsynapse_widget_question, wishOf(request))
    setTextViewText(R.id.tsynapse_widget_until, text(R.string.tsynapse_widget_until, clock(request.expiresAt)))
    val target = mapOf("category" to "agents", "approvalId" to request.id, "sessionId" to request.sessionId)
    setOnClickPendingIntent(R.id.tsynapse_widget_row, open("request", request.id, target))
  }

  private fun row(command: CommandLine): RemoteViews = layout(R.layout.tsynapse_widget_request).apply {
    val state = stateOf(command)
    setTextViewText(R.id.tsynapse_widget_question, command.name)
    setTextViewText(R.id.tsynapse_widget_until, state)
    val opensPage = command.asksFirst || command.isRunning || opensTheApp()
    val action = if (opensPage) R.string.tsynapse_widget_open_command else R.string.tsynapse_widget_run_command
    setContentDescription(R.id.tsynapse_widget_row, text(action, command.name, state))
    val press = if (opensPage) open("command", command.id, pageOf(command.id)) else pressIntent(context, command.id)
    setOnClickPendingIntent(R.id.tsynapse_widget_row, press)
  }

  private fun stateOf(command: CommandLine): String {
    val ranAt = command.ranAt?.let(::clock).orEmpty()
    return when (command.status) {
      RUNNING -> text(R.string.tsynapse_command_running)
      "succeeded" -> text(R.string.tsynapse_widget_command_done, ranAt)
      "failed" -> text(R.string.tsynapse_widget_command_failed, ranAt)
      else -> ""
    }
  }

  private fun wishOf(request: RequestLine): String = when (request.kind) {
    "question" -> text(R.string.tsynapse_widget_asks)
    "plan" -> text(R.string.tsynapse_widget_plans)
    else -> text(R.string.tsynapse_widget_wants, request.tool)
  }

  internal fun open(kind: String, id: String, target: Map<String, String>) =
    openAppIntent(context, "widget-$kind-$id", target)

  private fun pageOf(source: WidgetSource): Map<String, String> = when (source) {
    WidgetSource.DEVICES -> mapOf("category" to "devices")
    WidgetSource.AGENTS, WidgetSource.REQUESTS -> mapOf("category" to "agents")
    WidgetSource.COMMANDS -> pageOf(commandId = null)
  }

  internal fun RemoteViews.show(id: Int, text: String? = null) {
    if (text != null) setTextViewText(id, text)
    setViewVisibility(id, View.VISIBLE)
  }

  internal fun clock(at: Long): String {
    val day = DateUtils.FORMAT_SHOW_DATE or DateUtils.FORMAT_ABBREV_MONTH or DateUtils.FORMAT_NO_YEAR
    return DateUtils.formatDateTime(context, at, if (DateUtils.isToday(at)) DateUtils.FORMAT_SHOW_TIME else day)
  }

  internal fun layout(id: Int) = RemoteViews(context.packageName, id)

  internal fun text(@StringRes id: Int, vararg values: Any): String = context.getString(id, *values)
}
