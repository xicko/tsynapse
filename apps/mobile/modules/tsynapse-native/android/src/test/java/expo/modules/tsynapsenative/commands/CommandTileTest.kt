package expo.modules.tsynapsenative.commands

import android.app.Application
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.service.quicksettings.Tile
import expo.modules.tsynapsenative.testing.ReceivedRequest
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import expo.modules.tsynapsenative.tiles.TileTarget
import okhttp3.mockwebserver.MockResponse
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowLooper

private const val LONG_AGO = "2026-01-02T03:04:05Z"

internal fun jobAnswer(
  id: String,
  name: String,
  status: String? = null,
  asksFirst: Boolean = false,
  kind: String = COMMAND,
  startedAt: String = LONG_AGO,
): JSONObject =
  JSONObject()
    .put("id", id)
    .put("name", name)
    .put("kind", kind)
    .put("parameters", JSONObject().put(COMMAND, JSONObject().put("line", "nobody may read this").put("asksFirst", asksFirst)))
    .putOpt("lastRun", status?.let { JSONObject().put("status", it).put("startedAt", startedAt) })

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [33])
class CommandTileTest {
  private val services = TestServices()
  private val hub = services.hub
  private val service = Robolectric.buildService(CommandTile::class.java).create().get()
  private var jobs = listOf(jobAnswer("web", "Restart the web server"))
  private var runAnswer = { MockResponse().setResponseCode(202) }

  init {
    services.current.settings.useHub(hub.url)
    services.current.appLock.use(null)
    hub.respond = ::answer
  }

  @Before
  fun haveScreen() = shadowOf(context.packageManager).run {
    val screen = ComponentName(context, "Screen")
    addActivityIfNotPresent(screen)
    addIntentFilterForActivity(screen, IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) })
  }

  @After
  fun close() {
    service.onStopListening()
    services.close()
  }

  private fun answer(request: ReceivedRequest): MockResponse? = when (val path = request.path.substringBefore('?')) {
    "/api/v1/jobs" -> TestHub.json(JSONObject().put("items", JSONArray(jobs)).toString())
    "/api/v1/jobs/web/runs" -> runAnswer()
    else -> jobs.find { path == "/api/v1/jobs/${it.getString("id")}" }?.let { TestHub.json(it.toString()) } ?: TestHub.problem(404)
  }

  private val presses: Int
    get() = hub.requests.count { it.method == "POST" && it.path.endsWith("/runs") }

  private fun shows(label: String, state: String) = waitUntil("the tile shows $label, $state") {
    ShadowLooper.idleMainLooper()
    service.qsTile.label == label && service.qsTile.subtitle == state
  }

  private fun pressed(): Intent? {
    service.onClick()
    ShadowLooper.idleMainLooper()
    return shadowOf(context as Application).nextStartedActivity
  }

  private fun opensItsPage() {
    val opened = pressed()
    assertEquals("jobs" to "web", opened?.getStringExtra("category") to opened?.getStringExtra("jobId"))
    assertEquals(0, presses)
  }

  @Test
  fun `a press runs the only command, and the tile says how it ended`() {
    service.onStartListening()
    shows("Restart the web server", "Press to run")
    jobs = listOf(jobAnswer("web", "Restart the web server", status = "running"))
    assertNull(pressed())
    shows("Restart the web server", "Running")
    assertEquals(Tile.STATE_ACTIVE, service.qsTile.state)
    waitUntil("the hub hears it") { presses == 1 }
    assertNull(pressed())
    jobs = listOf(jobAnswer("web", "Restart the web server", status = "failed"))
    shows("Restart the web server", "Failed")
    assertEquals(1, presses)
  }

  @Test
  fun `a command that asks first opens its page`() {
    jobs = listOf(jobAnswer("web", "Stop", asksFirst = true))
    service.onStartListening()
    shows("Stop", "Asks in the app")
    opensItsPage()
  }

  @Test
  fun `with a lock on the app a press opens the page`() {
    services.current.appLock.use(0)
    service.onStartListening()
    shows("Restart the web server", "Press to run")
    opensItsPage()
  }

  @Test
  fun `other kinds of jobs are no commands, and with several the owner chooses`() {
    jobs = listOf(jobAnswer("a", "First"), jobAnswer("b", "Second"), jobAnswer("c", "Stand up", kind = "reminder"))
    service.onStartListening()
    shows("Run a command", "Choose one")
    services.current.commands.presser.choose(TileTarget("b", "Second"))
    service.onStopListening()
    service.onStartListening()
    shows("Second", "Press to run")
  }

  @Test
  fun `a refusal and a hub that is away are told, and a deleted command is forgotten`() {
    service.onStartListening()
    shows("Restart the web server", "Press to run")
    runAnswer = { TestHub.problem(409) }
    pressed()
    shows("Restart the web server", "Did not run")
    runAnswer = { MockResponse().setResponseCode(500) }
    pressed()
    shows("Restart the web server", "Hub is offline")
    jobs = emptyList()
    service.onStopListening()
    service.onStartListening()
    shows("Run a command", "Choose one")
    assertNull(services.current.commands.presser.chosen)
  }
}
