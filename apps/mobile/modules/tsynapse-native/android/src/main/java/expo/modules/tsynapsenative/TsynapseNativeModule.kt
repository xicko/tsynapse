package expo.modules.tsynapsenative

import android.Manifest
import android.content.Context
import android.content.Intent
import android.os.SystemClock
import android.os.Build
import android.os.PowerManager
import androidx.core.app.NotificationManagerCompat
import expo.modules.interfaces.permissions.Permissions
import expo.modules.interfaces.permissions.PermissionsResponse
import expo.modules.kotlin.Promise
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.OnScreen
import expo.modules.tsynapsenative.push.takeOpenedMessage
import expo.modules.tsynapsenative.push.takeReadMessage

private const val MESSAGE_OPENED = "onMessageOpened"
private const val TAILNET_CHANGED = "onTailnetChanged"

class TsynapseNativeModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val services: Services
    get() = Services.of(context)

  private val screens: SystemScreens
    get() = SystemScreens(context)

  @Volatile
  private var openedMessage: Map<String, String>? = null

  private val recentApps = RecentApps()

  private val tellTailnet: () -> Unit = { sendEvent(TAILNET_CHANGED) }

  override fun definition() = ModuleDefinition {
    Name("TsynapseNative")

    Events(MESSAGE_OPENED, TAILNET_CHANGED)

    OnStartObserving(TAILNET_CHANGED) { services.tailnet.listeners += tellTailnet }
    OnStopObserving(TAILNET_CHANGED) { services.tailnet.listeners -= tellTailnet }
    OnDestroy { services.tailnet.listeners -= tellTailnet }

    OnNewIntent { intent ->
      takeOpened(intent)?.let {
        openedMessage = it
        sendEvent(MESSAGE_OPENED)
      }
    }

    OnActivityEntersForeground { appContext.currentActivity?.let(recentApps::cameToFront) }
    OnActivityEntersBackground {
      OnScreen.path = null
      appContext.currentActivity?.let(recentApps::goesToBackground)
      services.refreshWidgets()
    }

    Function("setPageOnScreen") { path: String? -> OnScreen.path = path }
    Function("hideContentInRecentApps") { hidden: Boolean ->
      recentApps.hidesContent = hidden
      appContext.currentActivity?.let(recentApps::cameToFront)
    }
    Function("timeSinceStart") { SystemClock.elapsedRealtime().toDouble() }

    Function("getHubUrl") { services.settings.hubUrl }
    Function("setHubUrl") { hubUrl: String -> services.useHub(hubUrl) }
    Function("start") { services.start() }
    AsyncFunction("getState") { state() }

    Function("setConnectionService") { enabled: Boolean -> services.useConnectionService(enabled) }
    Function("setConnectionNotices") { enabled: Boolean -> services.useConnectionNotices(enabled) }
    Function("letLargeFilesUseMobileData") { enabled: Boolean -> services.letLargeFilesUseMobileData(enabled) }
    Function("setFetchesFiles") { enabled: Boolean -> services.fetchFiles(enabled) }

    AsyncFunction("askForNotifications") { promise: Promise -> askForNotifications(promise) }
    Function("openNotificationSettings") { screens.openNotificationSettings() }
    Function("openApprovalSettings") { screens.openChannelSettings(Channels.APPROVALS) }
    Function("openMirrorSettings") { screens.openMirrorSettings() }
    Function("openAppInfo") { screens.openAppInfo() }
    Function("askForUnrestrictedBattery") { screens.askForUnrestrictedBattery() }

    AsyncFunction("showOneTimeCodes") Coroutine { -> services.oneTimeCodes.showWithRoot() }
    Function("sendWaiting") { services.sendNow() }

    Function("openTailscale") { services.tailscale.open() }
    Function("connectTailscale") { services.tailnet.connect() }
    Function("connectTailscaleIfOff") { services.tailnet.connectIfOff() }
    Function("disconnectTailscale") { services.tailnet.disconnect() }
    Function("getTailnet") { services.tailnet.state().value }

    AsyncFunction("readWirelessAdb") Coroutine { -> services.wirelessAdb.state()?.toMap() }
    AsyncFunction("askRootAboutAdb") Coroutine { -> services.wirelessAdb.askRoot().value }
    AsyncFunction("verifyAdbPort") Coroutine { port: Int -> services.wirelessAdb.verify(port).value }
    AsyncFunction("openAdbPort") Coroutine { port: Int -> services.wirelessAdb.open(port).value }
    AsyncFunction("closeAdbPort") Coroutine { -> services.wirelessAdb.close().value }
    AsyncFunction("keepAdbPort") Coroutine { port: Int -> services.wirelessAdb.keepAfterRestart(port).value }
    AsyncFunction("forgetAdbPort") Coroutine { -> services.wirelessAdb.forgetAfterRestart().value }
    Function("openDeveloperOptions") { screens.openDeveloperOptions() }

    Function("canAddWidgets") { services.widgets.canBeAdded }
    Function("addWidget") { kind: String -> services.widgets.add(kind) }

    Function("takeOpenedMessage") {
      val message = openedMessage ?: takeOpened(appContext.currentActivity?.intent)
      openedMessage = null
      message
    }
  }

  private fun takeOpened(intent: Intent?): Map<String, String>? {
    val read = takeReadMessage(intent)
    return takeOpenedMessage(intent, services.settings::rememberOpenedMessage)?.also { read?.let(services::messageRead) }
  }

  private fun state(): Map<String, Any?> = services.mirrorState.toMap() + mapOf(
    "notificationsAllowed" to NotificationManagerCompat.from(context).areNotificationsEnabled(),
    "approvalsPassDoNotDisturb" to Channels.passesDoNotDisturb(context, Channels.APPROVALS),
    "mirrorAllowed" to MirrorListener.isAllowed(context),
    "batteryUnrestricted" to isBatteryUnrestricted(),
    "tailscaleInstalled" to services.tailscale.isInstalled,
    "pushSetUp" to services.push.isSetUp,
    "lastMessageAt" to services.settings.lastMessageAt?.toDouble(),
    "connectionService" to services.settings.connectionServiceEnabled,
    "connectionNotices" to services.settings.connectionNoticesEnabled,
    "largeFilesOverMobileData" to services.settings.largeFilesOverMobileData,
    "savesIntoFolders" to services.transfers.savesIntoFolders,
    "fetchesFiles" to services.settings.fetchesFiles,
    "packageName" to context.packageName,
  )

  private fun isBatteryUnrestricted(): Boolean =
    context.getSystemService(PowerManager::class.java)?.isIgnoringBatteryOptimizations(context.packageName) == true

  private fun askForNotifications(promise: Promise) {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
      Permissions.askForPermissionsWithPermissionsManager(
        appContext.permissions,
        promise,
        Manifest.permission.POST_NOTIFICATIONS,
      )
      return
    }
    val granted = NotificationManagerCompat.from(context).areNotificationsEnabled()
    promise.resolve(
      mapOf(PermissionsResponse.GRANTED_KEY to granted, PermissionsResponse.CAN_ASK_AGAIN_KEY to false)
    )
  }
}
