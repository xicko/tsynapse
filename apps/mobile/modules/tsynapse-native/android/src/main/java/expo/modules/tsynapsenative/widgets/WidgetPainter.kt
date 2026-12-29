package expo.modules.tsynapsenative.widgets

import android.content.Context
import android.text.format.DateUtils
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

  fun devices(state: WidgetState, height: Float, chosen: Set<String>): RemoteViews {
    val all = (state as? WidgetState.Known)?.listing?.devices().orEmpty()
    val devices = all.filter { it.id in chosen }.ifEmpty { all }
    val frame = frame(WidgetSource.DEVICES, state, R.string.tsynapse_widget_devices)
    if (devices.isNotEmpty()) {
      val online = devices.count { it.online }
      frame.setTextViewText(R.id.tsynapse_widget_summary, text(R.string.tsynapse_widget_online, online))
    }
    return frame.fill(devices.map(::row), state, height, R.string.tsynapse_widget_no_devices)
  }

  fun requests(state: WidgetState, height: Float): RemoteViews {
    val requests = (state as? WidgetState.Known)?.listing?.requests(now()).orEmpty()
    val frame = frame(WidgetSource.REQUESTS, state, R.string.tsynapse_widget_requests)
    if (requests.isNotEmpty()) {
      frame.setTextViewText(R.id.tsynapse_widget_summary, text(R.string.tsynapse_widget_waiting, requests.size))
    }
    return frame.fill(requests.map(::row), state, height, R.string.tsynapse_widget_no_requests)
  }

  fun commands(state: WidgetState, height: Float): RemoteViews {
    val commands = (state as? WidgetState.Known)?.listing?.commands().orEmpty()
    val frame = frame(WidgetSource.COMMANDS, state, R.string.tsynapse_widget_commands)
    return frame.fill(commands.map(::row), state, height, R.string.tsynapse_widget_no_commands)
  }

  private fun frame(source: WidgetSource, state: WidgetState, @StringRes title: Int): RemoteViews {
    val takenAt = (state as? WidgetState.Known)?.listing?.takenAt?.takeIf { it > 0 }
    return layout(R.layout.tsynapse_widget).apply {
      setTextViewText(R.id.tsynapse_widget_title, text(title))
      setTextViewText(R.id.tsynapse_widget_time, takenAt?.let(::clock).orEmpty())
      setOnClickPendingIntent(R.id.tsynapse_widget_refresh, refreshIntent(context, source))
      setOnClickPendingIntent(android.R.id.background, openAppIntent(context, "widget-$source", pageOf(source)))
    }
  }

  private fun RemoteViews.fill(
    rows: List<RemoteViews>,
    state: WidgetState,
    height: Float,
    @StringRes nothing: Int,
  ): RemoteViews {
    val problem = problemOf(state)
    val room = height - HEADER_HEIGHT
    val withoutNote = (room / ROW_HEIGHT).toInt()
    val fits = problem == null && rows.size <= withoutNote
    val shown = if (fits) rows else rows.take(((room - NOTE_HEIGHT) / ROW_HEIGHT).toInt().coerceAtLeast(0))
    val hidden = rows.size - shown.size
    val note = when {
      problem != null -> problem
      rows.isEmpty() -> text(nothing)
      hidden > 0 && shown.isNotEmpty() -> text(R.string.tsynapse_widget_more, hidden)
      else -> null
    }
    if (problem != null && room < NOTE_HEIGHT) setTextViewText(R.id.tsynapse_widget_summary, problem)
    removeAllViews(R.id.tsynapse_widget_rows)
    shown.forEach { addView(R.id.tsynapse_widget_rows, it) }
    setTextViewText(R.id.tsynapse_widget_note, note)
    setViewVisibility(R.id.tsynapse_widget_note, if (note == null) View.GONE else View.VISIBLE)
    return this
  }

  private fun problemOf(state: WidgetState): String? = when (state) {
    WidgetState.NoHub -> text(R.string.tsynapse_widget_no_hub)

    is WidgetState.Known -> when {
      state.listing == null -> text(R.string.tsynapse_widget_loading)
      state.listing.missed -> text(R.string.tsynapse_widget_hub_away)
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

  private fun open(kind: String, id: String, target: Map<String, String>) =
    openAppIntent(context, "widget-$kind-$id", target)

  private fun pageOf(source: WidgetSource): Map<String, String> = when (source) {
    WidgetSource.DEVICES -> mapOf("category" to "devices")
    WidgetSource.REQUESTS -> mapOf("category" to "agents")
    WidgetSource.COMMANDS -> pageOf(commandId = null)
  }

  private fun RemoteViews.show(id: Int, text: String? = null) {
    if (text != null) setTextViewText(id, text)
    setViewVisibility(id, View.VISIBLE)
  }

  private fun clock(at: Long): String {
    val day = DateUtils.FORMAT_SHOW_DATE or DateUtils.FORMAT_ABBREV_MONTH or DateUtils.FORMAT_NO_YEAR
    return DateUtils.formatDateTime(context, at, if (DateUtils.isToday(at)) DateUtils.FORMAT_SHOW_TIME else day)
  }

  private fun layout(id: Int) = RemoteViews(context.packageName, id)

  private fun text(@StringRes id: Int, vararg values: Any): String = context.getString(id, *values)
}
