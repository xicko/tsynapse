package expo.modules.tsynapsenative.widgets

import android.app.Application
import android.app.NotificationChannel
import android.app.NotificationManager
import android.appwidget.AppWidgetManager
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.net.ConnectivityManager
import android.view.View
import android.view.ViewGroup
import android.widget.TextView
import androidx.work.ListenableWorker.Result
import androidx.work.testing.TestListenableWorkerBuilder
import expo.modules.tsynapsenative.R
import expo.modules.tsynapsenative.atwork.AgentsAtWork
import expo.modules.tsynapsenative.commands.jobAnswer
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.schedule.WidgetWorker
import expo.modules.tsynapsenative.testing.HomeScreen
import expo.modules.tsynapsenative.testing.ReceivedRequest
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.installAnimals
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.shadows.ShadowLooper
import org.robolectric.shadows.ShadowNetwork
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit.HOURS
import java.util.concurrent.TimeUnit.MINUTES

@RunWith(RobolectricTestRunner::class)
class WidgetsTest {
  private val test = TestServices()
  private val services = test.current
  private val homeScreen = HomeScreen()
  private val now = System.currentTimeMillis()
  private var devices = emptyList<JSONObject>()
  private var requests = emptyList<JSONObject>()
  private var agents: List<JSONObject>? = emptyList()
  private var jobs = emptyList<JSONObject>()

  init {
    test.hub.respond = ::answer
  }

  @After
  fun close() = test.close()

  private fun answer(request: ReceivedRequest): MockResponse? = when (request.path.substringBefore('?')) {
    "/api/v1/devices" -> list(devices)
    "/api/v1/agents-at-work" -> agents?.let(::list) ?: TestHub.problem(404)
    "/api/v1/agent-approvals" -> list(requests)
    "/api/v1/jobs" -> list(jobs)
    "/api/v1/jobs/web/runs" -> MockResponse().setResponseCode(202)
    else -> null
  }

  private fun list(items: List<JSONObject>) = TestHub.json(JSONObject().put("items", JSONArray(items)).toString())

  private fun device(name: String, online: Boolean, battery: JSONObject? = null, seenAt: Long = now) = JSONObject()
    .put("id", "id-$name")
    .put("displayName", name)
    .put("online", online)
    .put("current", name == "this phone")
    .put("lastSeenAt", timestamp(seenAt))
    .putOpt("battery", battery)

  private fun battery(level: Int, charging: Boolean = false, measuredAt: Long = now) = JSONObject()
    .put("level", level)
    .put("charging", charging)
    .put("measuredAt", timestamp(measuredAt))

  private fun agent(id: String, waits: Boolean = false) = JSONObject()
    .put("sessionId", id)
    .put("title", "Title of $id")
    .put("nodeId", "node-1")
    .put("computer", "desk")
    .put("since", timestamp(now))
    .apply { if (waits) put("request", JSONObject().put("id", "request-1").put("tool", "a tool that nobody may read")) }

  private fun request(id: String, tool: String, expiresAt: Long, kind: String? = null) = JSONObject()
    .put("id", id)
    .put("sessionId", "session-1")
    .put("tool", tool)
    .putOpt("kind", kind)
    .put("summary", "a command that nobody may read")
    .put("reason", "a reason that nobody may read")
    .put("createdAt", timestamp(now))
    .put("expiresAt", timestamp(expiresAt))

  private fun add(source: WidgetSource, height: Float? = null) = homeScreen.addWithoutTellingTheApp(source, height)

  private fun refresh() {
    runBlocking { services.widgets.refreshNow() }
    waitForWork()
  }

  private fun waitForWork() = waitUntil("the widgets are refreshed") { test.active("widgets").isEmpty() }

  private fun waitForTheRefreshAtTheEnd() =
    waitUntil("the background work ended with a refresh") { test.work("widgets").any { it.state.isFinished } }

  private fun view(id: Int): View = homeScreen.view(id)

  private fun View.texts(): List<String> = when {
    visibility != View.VISIBLE -> emptyList()
    this is TextView -> listOf(text.toString()).filter { it.isNotEmpty() }
    this is ViewGroup -> (0 until childCount).flatMap { getChildAt(it).texts() }
    else -> emptyList()
  }

  private fun rows(id: Int): List<List<String>> {
    val rows = view(id).findViewById<ViewGroup>(R.id.tsynapse_widget_rows)
    return List(rows.childCount) { rows.getChildAt(it).texts() }
  }

  private fun text(id: Int, view: Int): String = view(id).findViewById<TextView>(view).text.toString()

  private fun note(id: Int): String? =
    view(id).findViewById<TextView>(R.id.tsynapse_widget_note).takeIf { it.visibility == View.VISIBLE }?.text?.toString()

  @Test
  fun `shows the other devices, first what is on and what has a battery`() {
    devices = listOf(
      device("a server", online = true),
      device("long away", online = false, seenAt = now - HOURS.toMillis(80)),
      device("this phone", online = true, battery = battery(50)),
      device("Tablet", online = true, battery = battery(12)),
      device("just gone", online = false),
      device("laptop", online = true, battery = battery(83, charging = true)),
    )
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    refresh()
    assertEquals(listOf("laptop", "Tablet", "a server", "just gone", "long away"), rows(id).map { it.first() })
    assertEquals(listOf("laptop", "83%"), rows(id)[0])
    assertTrue(rows(id)[3][1].startsWith("Seen "))
    assertEquals("3 online", text(id, R.id.tsynapse_widget_summary))
    assertEquals(null, note(id))
  }

  @Test
  fun `marks a battery that is low, and only while the reading is new`() {
    devices = listOf(
      device("low", online = true, battery = battery(12)),
      device("old", online = true, battery = battery(12, measuredAt = now - HOURS.toMillis(7))),
    )
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    refresh()
    val rows = view(id).findViewById<ViewGroup>(R.id.tsynapse_widget_rows)
    val marks = List(rows.childCount) { rows.getChildAt(it).findViewById<View>(R.id.tsynapse_widget_level_low).visibility }
    assertEquals(listOf(View.VISIBLE, View.GONE), marks)
  }

  @Test
  fun `a device stands beside its animal, and nothing else of its settings is kept`() {
    installAnimals()
    val config = JSONObject().put("character", "penguin").put("macAddress", "00:00:5e:00:53:01")
    devices = listOf(device("a desk", online = true).put("config", config), device("b phone", online = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    refresh()
    val rows = view(id).findViewById<ViewGroup>(R.id.tsynapse_widget_rows)
    val animals = List(rows.childCount) { rows.getChildAt(it).findViewById<View>(R.id.tsynapse_widget_animal).visibility }
    assertEquals(listOf(View.VISIBLE, View.GONE), animals)
    val kept = checkNotNull(services.settings.listing(WidgetSource.DEVICES.setting))
    assertTrue(kept.contains("penguin"))
    assertFalse(kept.contains("00:00:5e:00:53:01"))
  }

  @Test
  fun `a battery that is held has another sign than one that charges`() {
    devices = listOf(
      device("cable", online = true, battery = battery(62, charging = true)),
      device("dock", online = true, battery = battery(62, charging = true).put("holding", true)),
      device("pocket", online = true, battery = battery(62)),
    )
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    refresh()
    val rows = view(id).findViewById<ViewGroup>(R.id.tsynapse_widget_rows)
    fun shown(sign: Int) = List(rows.childCount) { rows.getChildAt(it).findViewById<View>(sign).visibility == View.VISIBLE }
    assertEquals(listOf(true, false, false), shown(R.id.tsynapse_widget_charging))
    assertEquals(listOf(false, true, false), shown(R.id.tsynapse_widget_held))
    val spoken = List(rows.childCount) { rows.getChildAt(it).contentDescription.toString().substringAfterLast(", battery ") }
    assertEquals(listOf("62 percent and charging", "62 percent, held and plugged in", "62 percent"), spoken)
  }

  @Test
  fun `shows as many rows as fit and says how many are left`() {
    devices = List(5) { device("device $it", online = true) }
    services.useHub(test.hub.url)
    val tall = add(WidgetSource.DEVICES, height = 300f)
    val middle = add(WidgetSource.DEVICES, height = 160f)
    val flat = add(WidgetSource.DEVICES, height = 60f)
    refresh()
    assertEquals(5 to null, rows(tall).size to note(tall))
    assertEquals(1 to "4 more", rows(middle).size to note(middle))
    assertEquals(0 to null, rows(flat).size to note(flat))
    assertEquals("5 online", text(flat, R.id.tsynapse_widget_summary))
  }

  @Test
  fun `shows who waits and who works, on which computer and since when`() {
    agents = listOf(agent("one", waits = true), agent("two"), agent("three"))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.AGENTS, height = 400f)
    refresh()
    assertEquals(listOf("Title of one", "Title of two", "Title of three"), rows(id).map { it.first() })
    assertTrue(rows(id)[0][1].startsWith("Waits for you on desk since "))
    assertTrue(rows(id)[1][1].startsWith("Works on desk since "))
    assertEquals("1 waiting", text(id, R.id.tsynapse_widget_summary))
    assertFalse(checkNotNull(services.settings.listing(WidgetSource.AGENTS.setting)).contains("nobody may read"))
    agents = listOf(agent("two"), agent("three"))
    refresh()
    assertEquals("2 working", text(id, R.id.tsynapse_widget_summary))
    agents = emptyList()
    refresh()
    assertEquals("No agent works now", note(id))
  }

  @Test
  fun `a press opens the session, and the button the page to start one`() {
    val screen = ComponentName(context, "Screen")
    shadowOf(context.packageManager).run {
      addActivityIfNotPresent(screen)
      addIntentFilterForActivity(screen, IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) })
    }
    agents = listOf(agent("one", waits = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.AGENTS, height = 400f)
    refresh()
    press(id, row = 0)
    assertEquals("one", opened()?.getStringExtra("sessionId"))
    view(id).findViewById<View>(R.id.tsynapse_widget_start).performClick()
    ShadowLooper.idleMainLooper()
    assertEquals("start", opened()?.getStringExtra("shows"))
  }

  private fun opened(): Intent? = shadowOf(context as Application).nextStartedActivity

  @Test
  fun `asks for the agents at work as long as it is on the home screen, also without the notification`() {
    val channels = context.getSystemService(NotificationManager::class.java)
    channels.deleteNotificationChannel(Channels.AT_WORK)
    channels.createNotificationChannel(NotificationChannel(Channels.AT_WORK, "off", NotificationManager.IMPORTANCE_NONE))
    services.useHub(test.hub.url)
    fun wants(): Boolean {
      runBlocking { services.push.register() }
      return test.hub.requests.last { "push-tokens" in it.path }.json.optBoolean("showsWork")
    }
    assertFalse(wants())
    val id = add(WidgetSource.AGENTS, height = 400f)
    assertTrue(wants())
    agents = listOf(agent("one"))
    services.showAgentsAtWork(AgentsAtWork(count = 1))
    waitForWork()
    assertEquals(1, rows(id).size)
  }

  @Test
  fun `says that the hub is too old for it, and does not ask again and again`() {
    agents = null
    services.useHub(test.hub.url)
    val id = add(WidgetSource.AGENTS, height = 400f)
    assertTrue(runBlocking { services.widgets.refreshNow() })
    assertEquals("Your hub is too old for this widget. Update it.", note(id))
  }

  @Test
  fun `says that an agent asks something or has a plan`() {
    requests = listOf(
      request("asks", "question", now + MINUTES.toMillis(4), kind = "question"),
      request("plans", "plan", now + MINUTES.toMillis(9), kind = "plan"),
    )
    services.useHub(test.hub.url)
    val id = add(WidgetSource.REQUESTS, height = 400f)
    refresh()
    assertEquals(listOf("Asks you something", "Has a plan to read"), rows(id).map { it.first() })
  }

  @Test
  fun `shows a waiting request without its command until it expires`() {
    requests = listOf(
      request("late", "Write", now + MINUTES.toMillis(9)),
      request("over", "Read", now - 1_000),
      request("first", "Bash", now + MINUTES.toMillis(4)),
    )
    services.useHub(test.hub.url)
    val id = add(WidgetSource.REQUESTS, height = 400f)
    refresh()
    assertEquals(listOf("Wants to use Bash", "Wants to use Write"), rows(id).map { it.first() })
    assertEquals("2 waiting", text(id, R.id.tsynapse_widget_summary))
    assertFalse(checkNotNull(services.settings.listing(WidgetSource.REQUESTS.setting)).contains("nobody may read"))
    assertEquals(1, test.active("late-widgets").size)
  }

  @Test
  fun `keeps the last list when the hub is away and says so`() {
    devices = listOf(device("laptop", online = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    refresh()
    test.hub.respond = { TestHub.problem(503) }
    refresh()
    assertEquals(listOf("laptop"), rows(id).map { it.first() })
    assertEquals("The hub cannot be reached", note(id))
    test.hub.respond = ::answer
    refresh()
    assertEquals(null, note(id))
  }

  @Test
  fun `asks again by itself while the hub is away`() = runBlocking {
    services.useHub(test.hub.url)
    add(WidgetSource.DEVICES)
    val worker = TestListenableWorkerBuilder<WidgetWorker>(context).build()
    test.hub.respond = { TestHub.problem(503) }
    assertEquals(Result.retry(), worker.doWork())
    test.hub.respond = ::answer
    assertEquals(Result.success(), worker.doWork())
  }

  @Test
  fun `a new network refreshes them`() {
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    devices = listOf(device("laptop", online = true))
    val networks = shadowOf(context.getSystemService(ConnectivityManager::class.java))
    networks.networkCallbacks.forEach { it.onAvailable(ShadowNetwork.newInstance(7)) }
    waitForWork()
    assertEquals(1, rows(id).size)
  }

  @Test
  fun `one that was just added asks the hub by itself`() {
    devices = listOf(device("laptop", online = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    DevicesWidget().onUpdate(context, AppWidgetManager.getInstance(context), intArrayOf(id))
    waitForTheRefreshAtTheEnd()
    assertEquals(listOf("laptop"), rows(id).map { it.first() })
  }

  @Test
  fun `has its own text without a hub, before the first answer and without entries`() {
    val devicesId = add(WidgetSource.DEVICES)
    val requestsId = add(WidgetSource.REQUESTS)
    services.widgets.paint()
    assertEquals("Open tsynapse to connect to your hub", note(devicesId))
    val mayAnswer = CountDownLatch(1)
    test.hub.respond = {
      mayAnswer.await()
      answer(it)
    }
    services.useHub(test.hub.url)
    assertEquals("Waiting for the hub", note(devicesId))
    mayAnswer.countDown()
    refresh()
    assertEquals("No other device in your tailnet yet", note(devicesId))
    assertEquals("No agent waits for an answer", note(requestsId))
  }

  @Test
  fun `forgets the devices of a hub that is no longer used`() {
    devices = listOf(device("laptop", online = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.DEVICES, height = 400f)
    refresh()
    services.useHub("http://127.0.0.1:1")
    assertEquals(emptyList<List<String>>(), rows(id))
    assertEquals("Waiting for the hub", note(id))
  }

  @Test
  fun `asks the hub only for what is on the home screen`() {
    services.useHub(test.hub.url)
    refresh()
    services.widgets.refreshSoon()
    assertEquals(emptyList<String>(), asked())
    assertEquals(0, test.work("widgets").size)
    add(WidgetSource.DEVICES)
    services.widgets.refreshSoon()
    waitForWork()
    assertEquals(1, test.work("widgets").size)
    refresh()
    assertEquals(setOf("/api/v1/devices"), asked().toSet())
  }

  private fun asked() = test.hub.requests.map { it.path }.filter { it.endsWith("/devices") || "approvals" in it }

  private val runs: Int
    get() = test.hub.requests.count { it.method == "POST" && it.path.endsWith("/web/runs") }

  private fun press(id: Int, row: Int) {
    val rows = view(id).findViewById<ViewGroup>(R.id.tsynapse_widget_rows)
    rows.getChildAt(row).performClick()
    ShadowLooper.idleMainLooper()
  }

  @Test
  fun `a press on a command runs it, and the widget keeps nothing of what it does`() {
    services.appLock.use(null)
    jobs = listOf(jobAnswer("web", "Restart"), jobAnswer("c", "Stand up", kind = "reminder"), jobAnswer("all", "Clean", asksFirst = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.COMMANDS, height = 400f)
    refresh()
    assertEquals(listOf(listOf("Clean"), listOf("Restart")), rows(id))
    assertFalse(services.settings.listing(WidgetSource.COMMANDS.setting).orEmpty().contains("nobody may read"))

    jobs = listOf(jobAnswer("web", "Restart", status = "running", startedAt = timestamp(now)))
    press(id, row = 1)
    waitForTheRefreshAtTheEnd()
    assertEquals(listOf(listOf("Restart", "Running")), rows(id))
    assertEquals(1, runs)
    assertEquals(15_000L, services.widgets.untilNextChange())
    jobs = listOf(jobAnswer("web", "Restart", status = "running", startedAt = timestamp(now - HOURS.toMillis(2))))
    refresh()
    assertEquals(null, services.widgets.untilNextChange())

    jobs = listOf(jobAnswer("web", "Restart", status = "succeeded"))
    refresh()
    assertTrue(rows(id)[0][1].startsWith("Done "))
  }

  @Test
  fun `one that asks first, and every one behind a lock, opens the app instead`() {
    services.appLock.use(null)
    jobs = listOf(jobAnswer("web", "Restart", asksFirst = true))
    services.useHub(test.hub.url)
    val id = add(WidgetSource.COMMANDS, height = 400f)
    refresh()
    press(id, row = 0)
    services.appLock.use(5)
    jobs = listOf(jobAnswer("web", "Restart"))
    refresh()
    press(id, row = 0)
    runBlocking { services.commands.pressInWidget("web") }
    waitForWork()
    assertEquals(0, runs)
  }
}
