package expo.modules.tsynapsenative.widgets

import android.app.Activity
import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Intent
import android.os.Bundle
import android.util.SizeF
import android.view.View
import android.view.ViewGroup
import android.widget.CheckBox
import android.widget.TextView
import androidx.core.view.children
import androidx.work.WorkInfo
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.android.controller.ActivityController
import org.robolectric.shadows.ShadowLooper

@RunWith(RobolectricTestRunner::class)
class DevicesOfWidgetTest {
  private val test = TestServices()
  private val manager = AppWidgetManager.getInstance(context)
  private var names = listOf("desk", "laptop", "tablet")
  private var newest = 0

  init {
    shadowOf(manager).setAllowedToBindAppWidgets(true)
    test.hub.respond = { if (it.path.endsWith("/devices")) devices() else null }
  }

  @After
  fun close() = test.close()

  private fun devices() = TestHub.json(JSONObject().put("items", JSONArray(names.map(::device))).toString())

  private fun device(name: String) = JSONObject()
    .put("id", "id-$name")
    .put("displayName", name)
    .put("online", true)
    .put("lastSeenAt", timestamp(System.currentTimeMillis()))

  private fun timesAsked() = test.hub.requests.count { it.path.endsWith("/devices") }

  private fun add(): Int {
    val sizes = Bundle().apply {
      putParcelableArrayList(AppWidgetManager.OPTION_APPWIDGET_SIZES, arrayListOf(SizeF(300f, 400f)))
    }
    newest += 1
    assertTrue(manager.bindAppWidgetIdIfAllowed(newest, ComponentName(context, DevicesWidget::class.java), sizes))
    return newest
  }

  private fun refresh() {
    runBlocking { test.current.widgets.refreshNow() }
    waitUntil("the widgets are refreshed") { test.active("widgets").isEmpty() }
  }

  private fun shown(id: Int): List<String> {
    val rows = shadowOf(manager).getViewFor(id).findViewById<ViewGroup>(R.id.tsynapse_widget_rows)
    return rows.children.map { it.findViewById<TextView>(R.id.tsynapse_widget_name_online).text.toString() }.toList()
  }

  private fun open(widget: Int): ActivityController<DevicesOfWidget> {
    val wish = Intent().putExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, widget)
    return Robolectric.buildActivity(DevicesOfWidget::class.java, wish).setup().also { waitUntilReady(it.get()) }
  }

  private fun waitUntilReady(page: Activity) = waitUntil("the page has its devices") {
    ShadowLooper.idleMainLooper()
    page.findViewById<View>(R.id.tsynapse_choice_done).isEnabled
  }

  private fun boxes(page: Activity) =
    page.findViewById<ViewGroup>(R.id.tsynapse_choice_rows).children.map { it as CheckBox }.toList()

  private fun ticked(page: Activity) = boxes(page).filter { it.isChecked }.map { it.text.toString() }

  private fun hint(page: Activity) = page.findViewById<TextView>(R.id.tsynapse_choice_hint).text.toString()

  private fun choose(widget: Int, vararg wanted: String) {
    val page = open(widget).get()
    boxes(page).forEach { it.isChecked = it.text.toString() in wanted }
    save(page)
  }

  private fun save(page: Activity) {
    page.findViewById<View>(R.id.tsynapse_choice_done).performClick()
    waitUntil("the choice is saved") {
      ShadowLooper.idleMainLooper()
      page.isFinishing
    }
    assertEquals(Activity.RESULT_OK, shadowOf(page).resultCode)
    waitUntil("the widgets were asked to refresh") {
      test.active("widgets").all { it.state == WorkInfo.State.ENQUEUED && it.runAttemptCount > 0 }
    }
  }

  @Test
  fun `two widgets show different devices, also after a restart`() {
    test.current.useHub(test.hub.url)
    val (first, second, third) = List(3) { add() }
    refresh()
    choose(first, "laptop")
    choose(second, "desk", "tablet")
    waitUntil("the widgets are drawn again") { test.active("widgets").isEmpty() }
    assertEquals(listOf(listOf("laptop"), listOf("desk", "tablet"), names), listOf(first, second, third).map(::shown))

    test.startProcess()
    refresh()
    assertEquals(listOf(listOf("laptop"), listOf("desk", "tablet"), names), listOf(first, second, third).map(::shown))
    assertEquals(listOf("desk", "tablet"), ticked(open(second).get()))
  }

  @Test
  fun `a removed device goes by itself, and without any that is left all are shown`() {
    test.current.useHub(test.hub.url)
    val id = add()
    refresh()
    choose(id, "laptop", "tablet")
    names = listOf("desk", "phone", "tablet")
    refresh()
    assertEquals(listOf("tablet"), shown(id))
    names = listOf("desk", "phone")
    refresh()
    assertEquals(names, shown(id))
  }

  @Test
  fun `no choice shows all, also new ones`() {
    test.current.useHub(test.hub.url)
    val id = add()
    refresh()
    choose(id, "laptop")
    choose(id)
    names = names + "watch"
    refresh()
    assertEquals(names, shown(id))
  }

  @Test
  fun `the page works from the list of the widget while the hub is away`() {
    test.current.useHub(test.hub.url)
    val id = add()
    refresh()
    test.hub.respond = { TestHub.problem(503) }
    val before = timesAsked()
    val page = open(id).get()
    assertEquals(names, boxes(page).map { it.text.toString() })
    assertEquals(before, timesAsked())
    choose(id, "desk")
    assertEquals(listOf("desk"), shown(id))
  }

  @Test
  fun `a page that is left changes nothing and says so to the home screen`() {
    test.current.useHub(test.hub.url)
    val id = add()
    refresh()
    choose(id, "desk")
    val page = open(id).get()
    boxes(page).forEach { it.isChecked = true }
    page.findViewById<View>(R.id.tsynapse_choice_cancel).performClick()
    assertTrue(page.isFinishing)
    assertEquals(Activity.RESULT_CANCELED, shadowOf(page).resultCode)
    assertEquals(id, shadowOf(page).resultIntent.getIntExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, 0))
    assertEquals(setOf("id-desk"), test.current.widgets.choices.of(id))
  }

  @Test
  fun `the first widget asks the hub for its devices, and says why there are none`() {
    val id = add()
    assertEquals("Open tsynapse to connect to your hub", hint(open(id).get()))
    test.hub.respond = { TestHub.problem(503) }
    test.current.settings.useHub(test.hub.url)
    val page = open(id).get()
    assertEquals("The hub cannot be reached", hint(page))
    save(page)
    test.hub.respond = { devices() }
    assertEquals(names, boxes(open(id).get()).map { it.text.toString() })
  }

  @Test
  fun `ticks stay when Android opens the page again`() {
    test.current.useHub(test.hub.url)
    val id = add()
    refresh()
    val page = open(id)
    boxes(page.get()).first().isChecked = true
    val again = page.recreate().get()
    waitUntilReady(again)
    assertEquals(listOf("desk"), ticked(again))
  }

  @Test
  fun `a removed widget leaves no choice behind, and the others keep theirs`() {
    test.current.useHub(test.hub.url)
    val (first, second) = List(2) { add() }
    refresh()
    choose(first, "laptop")
    choose(second, "desk")
    DevicesWidget().onDeleted(context, intArrayOf(first))
    waitUntil("the choice is gone") { test.current.widgets.choices.of(first).isEmpty() }
    assertEquals(setOf("id-desk"), test.current.widgets.choices.of(second))
  }
}
