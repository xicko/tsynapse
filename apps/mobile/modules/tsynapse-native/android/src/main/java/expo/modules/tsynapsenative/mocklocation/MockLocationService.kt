package expo.modules.tsynapsenative.mocklocation

import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import android.os.PowerManager
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat
import expo.modules.tsynapsenative.Services
import expo.modules.tsynapsenative.failures.wasLastEndedByHand
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.logFailure
import expo.modules.tsynapsenative.push.postNotice
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

private const val MOCK_LOCATION_ON = 7_203
private const val BETWEEN_POSITIONS = 1_000L
private const val UNTIL_ANDROID_BRINGS_IT_BACK = 5_000L
private const val BETWEEN_LOOKS = 100L

internal class MockLocationService : Service() {
  private val scope = CoroutineScope(Job() + Dispatchers.Default)
  private val mockLocations by lazy { Services.of(this).mockLocations }
  private val awake by lazy {
    getSystemService(PowerManager::class.java).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "tsynapse:mock-location")
      .apply { setReferenceCounted(false) }
  }
  private var following: Job? = null

  @Volatile
  private var lastStart = 0

  override fun onCreate() {
    super.onCreate()
    isThere = true
  }

  override fun onBind(intent: Intent?): IBinder? = null

  override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
    lastStart = startId
    if (!comesInFront()) {
      scope.launch { mockLocations.serviceWasRefused() }
      stopSelf()
      return START_NOT_STICKY
    }
    if (intent?.action == STOP) scope.launch { mockLocations.stopHere() }
    if (following == null) following = scope.launch { follow() }
    return START_STICKY
  }

  private suspend fun follow() {
    mockLocations.goOn()
    mockLocations.current.collectLatest { mock ->
      if (mock == null) return@collectLatest stopSelf(lastStart)
      postNotice(this, null, MOCK_LOCATION_ON) { noticeOf(mock) }
      while (true) {
        val position = mockLocations.place(mock) ?: return@collectLatest
        if (position.metersPerSecond > 0 ||
          !mockLocations.alarmEndsItOnTime
        ) {
          awake.acquire(mock.millisLeft.coerceAtLeast(1))
        } else {
          letSleep()
        }
        delay(BETWEEN_POSITIONS)
      }
    }
  }

  private fun noticeOf(mock: MockLocation?) = mockLocationNotice(this, mock, Services.of(this).settings.deviceId)

  private fun comesInFront(): Boolean = try {
    val type = when {
      Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE -> ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE
      else -> 0
    }
    ServiceCompat.startForeground(this, MOCK_LOCATION_ON, noticeOf(mockLocations.current.value), type)
    true
  } catch (refused: IllegalStateException) {
    logFailure("keeping the mock location alive", refused)
    false
  }

  private fun letSleep() {
    if (awake.isHeld) awake.release()
  }

  override fun onDestroy() {
    isThere = false
    scope.cancel()
    letSleep()
    super.onDestroy()
  }

  companion object {
    const val STOP = "tsynapse.mock-location.stop"

    @Volatile
    private var isThere = false

    suspend fun start(context: Context) = try {
      ContextCompat.startForegroundService(context, Intent(context, MockLocationService::class.java))
      Unit
    } catch (refused: IllegalStateException) {
      withTimeoutOrNull(UNTIL_ANDROID_BRINGS_IT_BACK) { while (!isThere) delay(BETWEEN_LOOKS) } ?: throw refused
    }
  }
}

internal fun mockLocationsOf(
  context: Context,
  database: ServiceDatabase,
  settings: ServiceSettings,
  hub: HubLink,
  scope: CoroutineScope,
  tellLater: () -> Unit,
  allowWithRoot: suspend () -> Boolean,
) = MockLocations(
  settings = settings,
  hub = hub,
  memory = MockMemory(database, ThisStart(context)),
  providers = MockProviders(context),
  alarm = EndAlarm(context),
  notice = LeftBehindNotice(context),
  scope = scope,
  allowWithRoot = allowWithRoot,
  startService = { MockLocationService.start(context) },
  wasEndedByHand = { wasLastEndedByHand(context) },
  tellLater = tellLater,
)
