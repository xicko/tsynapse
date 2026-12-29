package expo.modules.tsynapsenative.widgets

import android.app.Activity
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetManager.INVALID_APPWIDGET_ID
import android.content.Intent
import android.os.Bundle
import android.view.View
import android.view.ViewGroup
import android.widget.CheckBox
import android.widget.TextView
import androidx.core.view.children
import androidx.core.view.isNotEmpty
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.look.AppColor
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private const val TICKED = "ticked"

internal class DevicesOfWidget : Activity() {
  private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)

  private val rows: ViewGroup
    get() = findViewById(R.id.tsynapse_choice_rows)

  private val ticked: List<String>
    get() = rows.children.filter { (it as CheckBox).isChecked }.map { it.tag as String }.toList()

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    val widget = intent.getIntExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, INVALID_APPWIDGET_ID)
    val answer = Intent().putExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, widget)
    setResult(RESULT_CANCELED, answer)
    if (widget == INVALID_APPWIDGET_ID) return finish()
    theme.applyStyle(AppColor.of(this).style, true)
    setContentView(R.layout.tsynapse_choice)
    findViewById<View>(R.id.tsynapse_choice_cancel).setOnClickListener { finish() }
    scope.launch { offer(widget, answer, savedInstanceState?.getStringArrayList(TICKED)) }
  }

  override fun onSaveInstanceState(outState: Bundle) {
    super.onSaveInstanceState(outState)
    if (rows.isNotEmpty()) outState.putStringArrayList(TICKED, ArrayList(ticked))
  }

  override fun onDestroy() {
    super.onDestroy()
    scope.cancel()
  }

  private suspend fun offer(widget: Int, answer: Intent, tickedBefore: List<String>?) {
    val (state, chosen) = withContext(Dispatchers.IO) {
      val widgets = Services.of(this@DevicesOfWidget).widgets
      widgets.devicesToChoose() to (tickedBefore ?: widgets.choices.of(widget))
    }
    val devices = (state as? WidgetState.Known)?.listing?.devices().orEmpty()
    findViewById<View>(R.id.tsynapse_choice_working).visibility = View.GONE
    findViewById<TextView>(R.id.tsynapse_choice_hint).setText(if (devices.isEmpty()) whyNone(state) else R.string.tsynapse_choice_hint)
    devices.forEach { rows.addView(row(it, isTicked = it.id in chosen)) }
    findViewById<View>(R.id.tsynapse_choice_done).apply {
      isEnabled = true
      setOnClickListener { scope.launch { keep(widget, answer, ticked.toSet().takeIf { devices.isNotEmpty() }) } }
    }
  }

  private suspend fun keep(widget: Int, answer: Intent, devices: Set<String>?) {
    withContext(Dispatchers.IO) {
      val widgets = Services.of(this@DevicesOfWidget).widgets
      if (devices != null) widgets.choices.choose(widget, devices)
      widgets.paint()
      widgets.refreshSoon()
    }
    setResult(RESULT_OK, answer)
    finish()
  }

  private fun row(device: DeviceLine, isTicked: Boolean): View =
    (layoutInflater.inflate(R.layout.tsynapse_choice_row, rows, false) as CheckBox).apply {
      text = device.name
      tag = device.id
      isChecked = isTicked
    }

  private fun whyNone(state: WidgetState): Int = when {
    state !is WidgetState.Known -> R.string.tsynapse_widget_no_hub
    state.listing?.missed != false -> R.string.tsynapse_widget_hub_away
    else -> R.string.tsynapse_widget_no_devices
  }
}
