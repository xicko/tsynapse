package expo.modules.tsynapsenative

import android.Manifest
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.Process
import android.os.SystemClock
import androidx.core.app.NotificationManagerCompat
import expo.modules.interfaces.permissions.Permissions
import expo.modules.interfaces.permissions.PermissionsResponse
import expo.modules.kotlin.Promise
import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.functions.Coroutine
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.tsynapsenative.look.AppColor
import expo.modules.tsynapsenative.look.fadeOutPictureOf
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.OnScreen
import expo.modules.tsynapsenative.push.takeOpenedMessage
import expo.modules.tsynapsenative.push.takeReadBundle
import expo.modules.tsynapsenative.push.takeReadMessage
import expo.modules.tsynapsenative.wireless.PairingService

private const val MESSAGE_OPENED = "onMessageOpened"
private const val TAILNET_CHANGED = "onTailnetChanged"

class TsynapseNativeModule : Module() {
  private val context: Context
    get() = appContext.reactContext?.applicationContext ?: throw Exceptions.ReactContextLost()

  private val services: Services
    get() = Services.of(context)

  private val screens: SystemScreens
    get() = SystemScreens(context)

  private val language: AppLanguage
    get() = AppLanguage(context)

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

    OnActivityEntersForeground {
      appContext.currentActivity?.let(recentApps::cameToFront)
      services.mirror.appCameToFront()
    }
    OnActivityEntersBackground {
      OnScreen.path = null
      appContext.currentActivity?.let(recentApps::goesToBackground)
      services.widgets.refreshSoon()
    }

    Function("setPageOnScreen") { path: String? -> OnScreen.path = path }
    Function("hideContentInRecentApps") { hidden: Boolean ->
      recentApps.hidesContent = hidden
      appContext.currentActivity?.let(recentApps::cameToFront)
    }
    Function("setColor") { color: String -> AppColor.keep(context, color) }
    AsyncFunction("fadeOutPicture") Coroutine { -> appContext.currentActivity?.let { fadeOutPictureOf(it) } }
    Function("isInFront") { PageInFront.isThere }
    Function("timeSinceStart") { SystemClock.elapsedRealtime().toDouble() }

    Function("canChooseLanguage") { language.isSupported }
    Function("chosenLanguage") { language.chosen() }
    Function("chooseLanguage") { tag: String? -> language.choose(tag) }

    Function("getHubUrl") { services.settings.hubUrl }
    Function("setHubUrl") { hubUrl: String, before: String? -> services.useHub(hubUrl, before) }
    Function("start") { services.start() }
    Function("processStartedAt") { Process.getStartElapsedRealtime().toDouble() }
    AsyncFunction("getState") { state() }

    Function("setConnectionService") { enabled: Boolean -> services.useConnectionService(enabled) }
    Function("setConnectionNotices") { enabled: Boolean -> services.useConnectionNotices(enabled) }
    Function("letLargeFilesUseMobileData") { enabled: Boolean -> services.letLargeFilesUseMobileData(enabled) }
    Function("takeAnswersFromElsewhere") { enabled: Boolean -> services.settings.takesAnswersFromElsewhere = enabled }
    Function("tellsUse") { services.settings.tellsUse }
    Function("tellUse") { enabled: Boolean -> services.use.switch(enabled) }
    Function("setFetchesFiles") { enabled: Boolean -> services.fetchFiles(enabled) }

    AsyncFunction("askForNotifications") { promise: Promise -> askForNotifications(promise) }
    Function("openNotificationSettings") { screens.openNotificationSettings() }
    Function("openApprovalSettings") { screens.openChannelSettings(Channels.APPROVALS) }
    Function("openCodeSettings") { screens.openChannelSettings(Channels.CODES) }
    Function("openAtWorkSettings") { screens.openChannelSettings(Channels.AT_WORK) }
    Function("openKindSettings") { app: String, channel: String -> screens.openKindSettings(app, channel) }
    Function("openMirrorSettings") { screens.openMirrorSettings() }
    Function("openAppInfo") { screens.openAppInfo() }
    Function("askForUnrestrictedBattery") { screens.askForUnrestrictedBattery() }

    Function("sendWaiting") { services.mirror.sendNow() }
    Function("keepCodesHere") {
      services.phoneRoot.keepCodesHere()
      services.mirror.sendNow()
    }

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
    Function("openDeveloperOptions") { screens.openDeveloperOptions() }
    Function("openMockLocationChoice") { screens.openMockLocationChoice() }
    Function("canPairItself") { Build.VERSION.SDK_INT >= Build.VERSION_CODES.R }
    Function("openWirelessDebugging") {
      services.reportAdbNow()
      screens.openWirelessDebugging()
    }
    Function("pairWithComputer") { nodeId: String, name: String -> pairWithComputer(nodeId, name) }

    Function("canAddWidgets") { services.widgets.canBeAdded }
    Function("addWidget") { kind: String -> services.widgets.add(kind) }

    Function("takeOpenedMessage") {
      val message = openedMessage ?: takeOpened(appContext.currentActivity?.intent)
      openedMessage = null
      message
    }
  }

  private fun pairWithComputer(nodeId: String, name: String): String {
    if (!Channels.isShown(context, Channels.DEVICES)) return "no-notifications"
    PairingService.start(context, nodeId, name, screens.lacksDeveloperOptions)
    return if (screens.openWirelessDebugging()) "started" else "no-settings"
  }

  private fun takeOpened(intent: Intent?): Map<String, String>? {
    val read = takeReadMessage(intent)
    val readBundle = takeReadBundle(intent)
    return takeOpenedMessage(intent, services.settings::rememberOpenedMessage)?.also {
      read?.let(services.readMessages::wasOpened)
      readBundle?.let(services.readMessages::bundleWasRead)
    }
  }

  private fun state(): Map<String, Any?> = services.mirrorState.toMap() + mapOf(
    "notificationsAllowed" to NotificationManagerCompat.from(context).areNotificationsEnabled(),
    "approvalsPassDoNotDisturb" to Channels.passesDoNotDisturb(context, Channels.APPROVALS),
    "codesPassDoNotDisturb" to Channels.passesDoNotDisturb(context, Channels.CODES),
    "showsAgentsAtWork" to services.atWork.isOn,
    "mirrorAllowed" to MirrorListener.isAllowed(context),
    "batteryUnrestricted" to services.worksWhileThePhoneSleeps,
    "tailscaleInstalled" to services.tailscale.isInstalled,
    "pushSetUp" to services.push.isSetUp,
    "lastMessageAt" to services.settings.lastMessageAt?.toDouble(),
    "connectionService" to services.settings.connectionServiceEnabled,
    "connectionNotices" to services.settings.connectionNoticesEnabled,
    "largeFilesOverMobileData" to services.settings.largeFilesOverMobileData,
    "savesIntoFolders" to services.transfers.savesIntoFolders,
    "fetchesFiles" to services.settings.fetchesFiles,
    "takesAnswersFromElsewhere" to services.settings.takesAnswersFromElsewhere,
    "packageName" to context.packageName,
    "root" to services.phoneRoot.state(),
  )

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
      mapOf(PermissionsResponse.GRANTED_KEY to granted, PermissionsResponse.CAN_ASK_AGAIN_KEY to false),
    )
  }
}
