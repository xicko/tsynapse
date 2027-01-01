package expo.modules.tsynapsenative.mocklocation

import android.app.AlarmManager
import android.app.AppOpsManager
import android.app.Application
import android.app.ApplicationExitInfo
import android.app.Notification
import android.app.NotificationManager
import android.content.Intent
import android.location.LocationManager
import android.os.Bundle
import android.os.Process
import android.os.SystemClock
import android.provider.Settings
import com.google.firebase.messaging.RemoteMessage
import expo.modules.tsynapsenative.failures.appEnded
import expo.modules.tsynapsenative.hub.timestamp
import expo.modules.tsynapsenative.push.PushService
import expo.modules.tsynapsenative.root.RootChoice
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.testing.FakeSu
import expo.modules.tsynapsenative.testing.ShadowTestProviders
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import org.json.JSONArray
import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadow.api.Shadow
import org.robolectric.shadows.ShadowLog

private const val HUB_TIME = 1_767_366_000_000L
private const val HOUR = 3_600_000L

@RunWith(RobolectricTestRunner::class)
@Config(shadows = [ShadowTestProviders::class])
class MockLocationsTest {
  @get:Rule
  val folder = TemporaryFolder()

  private val su by lazy { FakeSu(folder.root) }
  private val test by lazy { TestServices(su.searchPath) }
  private val hub by lazy { test.hub }
  private val providers: ShadowTestProviders = Shadow.extract(context.getSystemService(LocationManager::class.java))
  private val rights = shadowOf(context.getSystemService(AppOpsManager::class.java))
  private val alarms = shadowOf(context.getSystemService(AlarmManager::class.java))
  private val push = Robolectric.buildService(PushService::class.java).get()

  @Volatile
  private var state: JSONObject? = null

  @Volatile
  private var isAway = false

  @Before
  fun prepare() {
    allow(true)
    providers.setLocationEnabled(true)
    test.current.settings.useHub(hub.url)
    hub.respond = { request ->
      when {
        isAway -> TestHub.problem(503)
        request.path.endsWith("/mock-location") -> state?.let { TestHub.json(it.toString()) }
        request.path.endsWith("/mock-location/report") -> answerTo(request.json)
        else -> null
      }
    }
  }

  @After
  fun close() = test.close()

  private fun allow(isAllowed: Boolean) = rights.setMode(
    AppOpsManager.OPSTR_MOCK_LOCATION,
    Process.myUid(),
    context.packageName,
    if (isAllowed) AppOpsManager.MODE_ALLOWED else AppOpsManager.MODE_ERRORED,
  )

  private fun answerTo(report: JSONObject): MockResponse {
    val now = state?.takeIf { it.getLong("revision") == report.getLong("revision") }
      ?.put("state", report.getString("state"))?.put("phoneRevision", report.getLong("revision"))
    return TestHub.json((now ?: state ?: JSONObject()).toString())
  }

  private fun asks(revision: Long = 1, said: String = "asked", endsIn: Long = HOUR) {
    val point = JSONObject().put("latitude", 52.5).put("longitude", 13.4)
    val next = JSONObject().put("latitude", 52.6).put("longitude", 13.4)
    state = JSONObject()
      .put("deviceId", "phone-1")
      .put("revision", revision)
      .put("phoneRevision", 0)
      .put("state", said)
      .put("points", if (said == "stopped") JSONArray() else JSONArray(listOf(point, next)))
      .put("metersPerSecond", 10)
      .put("repeat", "once")
      .put("isPaused", false)
      .put("travelled", 0)
      .put("since", timestamp(HUB_TIME))
      .put("now", timestamp(HUB_TIME))
      .put("endsAt", timestamp(HUB_TIME + endsIn))
      .put("startedBy", JSONObject().put("kind", "device").put("name", "Laptop"))
  }

  private fun nudge() = push.onMessageReceived(RemoteMessage(Bundle().apply { putString("nudge", "mock-location") }))

  private val mocks: MockLocations
    get() = test.current.mockLocations

  private fun reports() = hub.requests.filter { it.path.endsWith("/report") }.map { it.json }

  private fun lastReport() = reports().last().let { it.getString("state") to it.optString("problem") }

  private fun isMocked() = providers.mocked.isNotEmpty()

  private fun place() = runBlocking { mocks.current.value?.let { mocks.place(it) } }

  private fun sleep(millis: Long) = SystemClock.setCurrentTimeMillis(SystemClock.uptimeMillis() + millis)

  private fun startAgain() {
    test.startProcess()
    runBlocking { mocks.goOn() }
  }

  @Test
  fun `a nudge begins it, says so, and the phone moves by the clock of the hub`() {
    asks()
    nudge()
    assertEquals("running" to "", lastReport())
    assertTrue(isMocked())
    assertEquals(MockLocationService::class.java.name, shadowOf(context as Application).nextStartedService.component?.className)
    sleep(10_000)
    assertEquals(100.0, checkNotNull(place()).travelled, 1.0)
    assertEquals(setOf("gps", "network", "fused"), providers.mocked.keys)
    val put = checkNotNull(providers.mocked["gps"])
    assertEquals(52.5009, put.latitude, 0.0001)
    assertEquals(10f, put.speed, 0f)
  }

  @Test
  fun `the notification says who started it, and Stop works without the hub`() {
    asks()
    nudge()
    val service = Robolectric.buildService(MockLocationService::class.java).create().startCommand(0, 1)
    val notice = shadowOf(service.get()).lastForegroundNotification
    assertEquals("Mock location is on", notice.extras.getCharSequence(Notification.EXTRA_TITLE))
    assertTrue(notice.extras.getCharSequence(Notification.EXTRA_TEXT).toString().startsWith("Started by Laptop, ends at "))

    isAway = true
    service.withIntent(Intent(shadowOf(notice.actions.single().actionIntent).savedIntent)).startCommand(0, 2)
    waitUntil("the real location is back") { !mocks.isRunning && !isMocked() }
    isAway = false
    waitUntil("the hub hears of it") { runBlocking { mocks.catchUp() } && lastReport() == "stopped" to "" }
    service.destroy()
  }

  @Test
  fun `a change that arrives after a stop here does not begin it again`() {
    asks()
    nudge()
    isAway = true
    runBlocking { mocks.stopHere() }
    asks(revision = 2, said = "running")
    isAway = false
    hub.respond = { request ->
      if (request.path.endsWith("/report")) asks(revision = 3, said = "stopped")
      state?.takeIf { "/mock-location" in request.path }?.let { TestHub.json(it.toString()) }
    }
    nudge()
    assertFalse(mocks.isRunning)
    assertFalse(isMocked())
  }

  @Test
  fun `it ends at its end, also when Android had stopped the app`() {
    asks()
    nudge()
    val alarm = checkNotNull(alarms.nextScheduledAlarm)
    assertEquals((SystemClock.elapsedRealtime() + HOUR).toDouble(), alarm.triggerAtTime.toDouble(), 5_000.0)
    assertTrue(alarm.isAllowWhileIdle)
    sleep(HOUR + 1)
    startAgain()
    assertFalse(mocks.isRunning)
    assertFalse(isMocked())
  }

  @Test
  fun `it goes on after Android stopped the app, but not after a restart of the phone`() {
    asks()
    nudge()
    startAgain()
    assertTrue(mocks.isRunning)
    assertTrue(isMocked())
    Settings.Global.putInt(context.contentResolver, Settings.Global.BOOT_COUNT, 7)
    startAgain()
    assertFalse(mocks.isRunning)
    waitUntil("the hub hears of it") { runBlocking { mocks.catchUp() } && lastReport() == "stopped" to "" }
  }

  @Test
  fun `stopped in the list of active apps of Android, it does not go on`() {
    asks()
    nudge()
    appEnded(at = System.currentTimeMillis(), ApplicationExitInfo.REASON_USER_REQUESTED)
    startAgain()
    assertFalse(mocks.isRunning)
    assertFalse(isMocked())
    waitUntil("the hub hears of it") { runBlocking { mocks.catchUp() } && lastReport() == "stopped" to "" }
  }

  @Test
  fun `after its data was cleared the app still gives the real location back`() {
    asks()
    nudge()
    test.current.settings.useHub("http://other.test:7420")
    MockMemory(ServiceDatabase(context), ThisStart(context)).hasTakenProviders = false
    startAgain()
    assertFalse(isMocked())
  }

  @Test
  fun `a hub that does not know the phone any more ends it, as does one that refuses it`() {
    for (status in listOf(404, 403, 401)) {
      hub.respond = { request -> if (request.path.endsWith("/report")) TestHub.noContent() else state?.let { TestHub.json("$it") } }
      state?.let { asks(revision = it.getLong("revision") + 1) } ?: asks()
      val usual = hub.respond
      hub.respond = { if ("/mock-location" in it.path) usual(it) else null }
      nudge()
      assertTrue("$status", isMocked())
      hub.respond = { if ("/mock-location" in it.path) TestHub.problem(status) else null }
      runBlocking { mocks.look() }
      assertFalse("$status", mocks.isRunning)
      assertFalse("$status", isMocked())
    }
  }

  @Test
  fun `an answer of the hub before does not begin anything at the next one`() {
    asks()
    hub.respond = { request ->
      if (request.path.endsWith("/mock-location")) test.current.settings.useHub("http://other.test:7420")
      state?.let { TestHub.json("$it") }
    }
    assertFalse(runBlocking { mocks.look() })
    assertFalse(mocks.isRunning)
  }

  @Test
  fun `what the hub ended ends here, and what failed before does not begin later`() {
    asks()
    nudge()
    asks(revision = 2, said = "stopped")
    nudge()
    assertFalse(isMocked())
    assertEquals(2, reports().last().getLong("revision"))
    asks(revision = 3, said = "failed")
    nudge()
    assertFalse(mocks.isRunning)
  }

  @Test
  fun `it says why it cannot begin`() {
    allow(false)
    asks()
    nudge()
    assertEquals("failed" to "not-allowed", lastReport())
    allow(true)
    providers.setLocationEnabled(false)
    asks(revision = 2)
    nudge()
    assertEquals("failed" to "location-off", lastReport())
    assertFalse(isMocked())
  }

  @Test
  fun `when the right is taken away meanwhile, the phone says what is left and gives it back later`() {
    shadowOf(context as Application).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
    val notifications = context.getSystemService(NotificationManager::class.java)
    asks()
    nudge()
    allow(false)
    assertNull(place())
    waitUntil("the hub hears of it") { lastReport() == "failed" to "not-allowed" }
    val left = notifications.activeNotifications.single().notification
    assertEquals("The mock location cannot be removed", left.extras.getCharSequence(Notification.EXTRA_TITLE))
    allow(true)
    runBlocking { mocks.giveBackWhatIsLeft() }
    assertFalse(isMocked())
    assertTrue(notifications.activeNotifications.isEmpty())
  }

  @Test
  fun `an answer about an earlier revision is not told once there is a later one`() {
    allow(false)
    asks()
    val answers = hub.respond
    hub.respond = { if (it.path.endsWith("/report")) TestHub.problem(503) else answers(it) }
    runBlocking { mocks.look() }
    allow(true)
    asks(revision = 2)
    hub.respond = answers
    val before = reports().size
    runBlocking { mocks.look() }
    assertEquals(listOf(2L to "running"), reports().drop(before).map { it.getLong("revision") to it.getString("state") })
    assertTrue(isMocked())
  }

  @Test
  fun `a hub that no longer waits for the phone gets its real location back at once`() {
    asks()
    val answers = hub.respond
    hub.respond = { request ->
      when {
        request.path.endsWith("/report") -> TestHub.json(checkNotNull(state).put("state", "failed").toString())
        else -> answers(request)
      }
    }
    runBlocking { mocks.look() }
    assertEquals(1, reports().size)
    assertFalse(mocks.isRunning)
    assertFalse(isMocked())
    assertNull(alarms.nextScheduledAlarm)
  }

  @Test
  fun `the hub answers a report with the longest route, and it counts as told`() {
    asks()
    val point = JSONObject().put("latitude", 52.123456789).put("longitude", 13.123456789)
    checkNotNull(state).put("points", JSONArray(List(2_000) { point }))
    nudge()
    assertTrue(mocks.isRunning)
    assertTrue(runBlocking { mocks.catchUp() })
    assertEquals(1, reports().size)
  }

  @Test
  fun `a report says whether this start has begun, also after a restart of the app`() {
    asks()
    checkNotNull(state).put("firstRevision", 1)
    nudge()
    assertFalse(reports().last().has("hasBegun"))
    place()
    allow(false)
    startAgain()
    waitUntil("the hub hears of it") { lastReport() == "failed" to "not-allowed" }
    assertTrue(reports().last().getBoolean("hasBegun"))
    asks(revision = 2)
    checkNotNull(state).put("firstRevision", 2)
    nudge()
    assertEquals(2, reports().last().getLong("revision"))
    assertFalse(reports().last().has("hasBegun"))
  }

  @Test
  fun `with root it allows itself at a start, but not what was taken away while it ran`() {
    su.agrees().knows("cmd")
    RootMemory(ServiceDatabase(context)).choice = RootChoice.AGREED
    allow(false)
    asks()
    checkNotNull(state).put("firstRevision", 1)
    nudge()
    assertEquals(1, su.commands.count { "android:mock_location allow" in it })
    allow(true)
    asks(revision = 2)
    checkNotNull(state).put("firstRevision", 2)
    nudge()
    place()
    allow(false)
    startAgain()
    waitUntil("the hub hears of it") { lastReport() == "failed" to "not-allowed" }
    assertEquals(1, su.commands.count { "android:mock_location allow" in it })
  }

  @Test
  fun `a hub that does not send the start hears nothing of it`() {
    asks()
    nudge()
    place()
    runBlocking { mocks.stopHere() }
    waitUntil("the hub hears of it") { lastReport() == "stopped" to "" }
    assertFalse(reports().any { it.has("hasBegun") })
  }

  @Test
  fun `another hub ends it`() {
    asks()
    nudge()
    test.current.useHub("http://other.test:7420")
    waitUntil("the real location is back") { !mocks.isRunning && !isMocked() }
  }

  @Test
  fun `no place is in the log of the phone`() {
    asks()
    nudge()
    place()
    assertFalse(ShadowLog.getLogs().any { "52.5" in "${it.msg} ${it.throwable}" || "13.4" in "${it.msg} ${it.throwable}" })
  }
}
