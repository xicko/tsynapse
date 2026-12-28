package expo.modules.tsynapsenative.tiles

import android.app.Application
import android.content.ComponentName
import android.content.Intent
import android.content.IntentFilter
import android.service.quicksettings.Tile
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.testing.ReceivedRequest
import expo.modules.tsynapsenative.testing.TestHub
import expo.modules.tsynapsenative.testing.TestServices
import expo.modules.tsynapsenative.testing.context
import expo.modules.tsynapsenative.testing.waitUntil
import okhttp3.mockwebserver.MockResponse
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.Robolectric
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config
import org.robolectric.shadows.ShadowLooper
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.concurrent.thread

private const val DESK = """"id":"desk-1","displayName":"desk""""
private const val ASLEEP = """{$DESK,"online":false,"wakeHelp":{"chance":"likely"}}"""
private const val LAST_WAKE = """"lastWake":{"startedAt":"2026-01-02T03:04:05Z","cameOnline":false}"""
private const val WAKING = """{$DESK,"online":false,"wakeHelp":{"chance":"likely"},$LAST_WAKE}"""
private const val AWAKE = """{$DESK,"online":true,"wakeHelp":{"chance":"likely"}}"""

@RunWith(RobolectricTestRunner::class)
class WakeTileTest {
  private val services = TestServices()
  private val hub = services.hub
  private val service = Robolectric.buildService(WakeTile::class.java).create().get()
  private var desk = ASLEEP
  private var devices = listOf(ASLEEP)
  private var wakeAnswer = { MockResponse().setResponseCode(202) }

  init {
    services.current.settings.useHub(hub.url)
    hub.respond = ::answer
  }

  @After
  fun close() {
    service.onStopListening()
    services.close()
  }

  private fun answer(request: ReceivedRequest): MockResponse? = when (request.path) {
    "/api/v1/devices" -> TestHub.json("""{"items":[${devices.joinToString(",")}]}""")
    "/api/v1/devices/desk-1" -> if (desk.isEmpty()) TestHub.problem(404) else TestHub.json(desk)
    "/api/v1/devices/desk-1/wake" -> wakeAnswer()
    else -> null
  }

  private val wakes: Int
    get() = hub.requests.count { it.method == "POST" && it.path.endsWith("/desk-1/wake") }

  private fun chooseDesk() = services.current.waker.choose(TileTarget("desk-1", "desk"))

  private fun shows(label: String, state: String) = waitUntil("the tile shows $label, $state") {
    ShadowLooper.idleMainLooper()
    service.qsTile.label == label && service.qsTile.subtitle == state
  }

  private fun pressed(): Intent? {
    service.onClick()
    ShadowLooper.idleMainLooper()
    return shadowOf(context as Application).nextStartedActivity
  }

  private fun haveScreen() = shadowOf(context.packageManager).run {
    val screen = ComponentName(context, "Screen")
    addActivityIfNotPresent(screen)
    addIntentFilterForActivity(screen, IntentFilter(Intent.ACTION_MAIN).apply { addCategory(Intent.CATEGORY_LAUNCHER) })
  }

  @Test
  fun `a press wakes the chosen computer, and the tile says when it is on`() {
    chooseDesk()
    service.onStartListening()
    shows("desk", "Off")
    assertEquals(Tile.STATE_INACTIVE, service.qsTile.state)
    desk = WAKING
    assertNull(pressed())
    shows("desk", "Waking")
    waitUntil("the hub hears it") { wakes == 1 }
    service.onClick()
    desk = AWAKE
    shows("desk", "On")
    assertEquals(Tile.STATE_ACTIVE, service.qsTile.state)
    assertEquals(1, wakes)
  }

  @Test
  @Config(sdk = [33])
  fun `a computer that is on is not woken, the press opens its page`() {
    haveScreen()
    chooseDesk()
    desk = AWAKE
    service.onStartListening()
    shows("desk", "On")
    val opened = pressed()
    assertEquals("devices" to "desk-1", opened?.getStringExtra("category") to opened?.getStringExtra("deviceId"))
    assertEquals(0, wakes)
  }

  @Test
  fun `the only computer that can be woken is found by itself`() {
    devices = listOf(
      """{"id":"phone","displayName":"phone","online":true}""",
      """{"id":"attic","displayName":"attic","online":true,"wakeHelp":{"chance":"no-card"}}""",
      """{"id":"theirs","displayName":"theirs","online":true,"belongsToOther":true,"wakeHelp":{"chance":"likely"}}""",
      ASLEEP,
    )
    service.onStartListening()
    shows("desk", "Off")
    assertEquals("desk-1", services.current.waker.chosen?.id)
  }

  @Test
  @Config(sdk = [33])
  fun `with several computers the owner chooses`() {
    haveScreen()
    devices = listOf(ASLEEP, ASLEEP.replace("desk", "attic"))
    service.onStartListening()
    shows("Wake a computer", "Choose one")
    assertNull(services.current.waker.chosen)
    assertEquals("devices", pressed()?.getStringExtra("category"))
  }

  @Test
  fun `a computer that is gone is forgotten`() {
    chooseDesk()
    desk = ""
    devices = emptyList()
    service.onStartListening()
    shows("Wake a computer", "Choose one")
    assertNull(services.current.waker.chosen)
  }

  @Test
  fun `says when the hub is away, when nobody can wake it, and that it was woken just now`() {
    chooseDesk()
    service.onStartListening()
    shows("desk", "Off")
    for ((status, state) in listOf(500 to "Hub is offline", 503 to "Cannot be woken", 429 to "Waking")) {
      services.current.waker.choose(TileTarget("desk-1", "desk"))
      wakeAnswer = { if (status == 500) MockResponse().setResponseCode(500) else TestHub.problem(status) }
      desk = WAKING
      pressed()
      shows("desk", state)
    }
  }

  @Test
  fun `Android does not wait while the app starts`() {
    chooseDesk()
    val current = services.current
    val begun = CountDownLatch(1)
    val answered = CountDownLatch(1)
    var wasAnswered = false
    Services.replace(null)
    val start = thread {
      synchronized(Services) {
        begun.countDown()
        wasAnswered = answered.await(5, TimeUnit.SECONDS)
        Services.replace(current)
      }
    }
    begun.await()
    service.onStartListening()
    answered.countDown()
    start.join()
    assertTrue(wasAnswered)
    shows("desk", "Off")
  }

  @Test
  fun `another hub has other computers`() {
    chooseDesk()
    services.current.useHub("http://127.0.0.1:1")
    assertNull(services.current.waker.chosen)
  }

  @Test
  @Config(sdk = [28])
  fun `older phones have the name and no second line`() {
    chooseDesk()
    service.onStartListening()
    waitUntil("the hub answered") {
      ShadowLooper.idleMainLooper()
      hub.requests.any { it.path.endsWith("/desk-1") }
    }
    assertEquals("desk", service.qsTile.label)
    assertTrue(service.qsTile.state == Tile.STATE_INACTIVE)
  }
}
