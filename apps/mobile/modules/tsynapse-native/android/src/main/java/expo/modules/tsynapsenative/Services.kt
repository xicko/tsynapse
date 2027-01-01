package expo.modules.tsynapsenative

import android.content.Context
import android.os.Process
import android.service.notification.StatusBarNotification
import expo.modules.tsynapsenative.atwork.AgentsAtWork
import expo.modules.tsynapsenative.atwork.AtWorkNotice
import expo.modules.tsynapsenative.battery.Battery
import expo.modules.tsynapsenative.battery.BatteryReporter
import expo.modules.tsynapsenative.bubble.Answers
import expo.modules.tsynapsenative.bubble.AppLock
import expo.modules.tsynapsenative.bubble.Bubbles
import expo.modules.tsynapsenative.bubble.LockFromElsewhere
import expo.modules.tsynapsenative.bubble.SessionApi
import expo.modules.tsynapsenative.camera.cameraPhotosOf
import expo.modules.tsynapsenative.chat.ChatApi
import expo.modules.tsynapsenative.clipboard.PhoneWithRoot
import expo.modules.tsynapsenative.clipboard.SharedClipboard
import expo.modules.tsynapsenative.commands.Commands
import expo.modules.tsynapsenative.connection.HubConnection
import expo.modules.tsynapsenative.connection.TailnetLink
import expo.modules.tsynapsenative.connection.Tailscale
import expo.modules.tsynapsenative.device.FactsReporter
import expo.modules.tsynapsenative.device.PhoneFacts
import expo.modules.tsynapsenative.device.PhoneState
import expo.modules.tsynapsenative.device.PhoneStateReporter
import expo.modules.tsynapsenative.documents.Documents
import expo.modules.tsynapsenative.explorer.Explorer
import expo.modules.tsynapsenative.explorer.ExplorerJobs
import expo.modules.tsynapsenative.explorer.PartNotes
import expo.modules.tsynapsenative.explorer.PhoneStorage
import expo.modules.tsynapsenative.explorer.asPeopleCount
import expo.modules.tsynapsenative.explorer.typeByEnding
import expo.modules.tsynapsenative.failures.AppFailures
import expo.modules.tsynapsenative.hub.HubApi
import expo.modules.tsynapsenative.hub.HubCalls
import expo.modules.tsynapsenative.hub.HubLink
import expo.modules.tsynapsenative.hub.NetworkNews
import expo.modules.tsynapsenative.hub.NetworkWatch
import expo.modules.tsynapsenative.hub.TailnetGuard
import expo.modules.tsynapsenative.hub.TailscaleTunnel
import expo.modules.tsynapsenative.inuse.PhoneScreen
import expo.modules.tsynapsenative.inuse.UseReporter
import expo.modules.tsynapsenative.inuse.tellUse
import expo.modules.tsynapsenative.locked.WaitingMark
import expo.modules.tsynapsenative.mirror.AnswerApi
import expo.modules.tsynapsenative.mirror.AnswersFromElsewhere
import expo.modules.tsynapsenative.mirror.DeliveryPause
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.mirror.MirrorState
import expo.modules.tsynapsenative.mirror.NotificationFilter
import expo.modules.tsynapsenative.mirror.NotificationKeeper
import expo.modules.tsynapsenative.mirror.NotificationMirror
import expo.modules.tsynapsenative.mirror.NotificationReader
import expo.modules.tsynapsenative.mirror.OneTimeCodes
import expo.modules.tsynapsenative.mirror.OutboxDelivery
import expo.modules.tsynapsenative.mirror.RemovalReport
import expo.modules.tsynapsenative.mirror.Standing
import expo.modules.tsynapsenative.mocklocation.mockLocationsOf
import expo.modules.tsynapsenative.neighbours.LocalNetworks
import expo.modules.tsynapsenative.neighbours.NeighbourReporter
import expo.modules.tsynapsenative.onlookers.Onlookers
import expo.modules.tsynapsenative.onlookers.OnlookersNotice
import expo.modules.tsynapsenative.push.ArrivingMessages
import expo.modules.tsynapsenative.push.CatchUp
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.FirebasePushTokens
import expo.modules.tsynapsenative.push.LostMessages
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.MessagesBack
import expo.modules.tsynapsenative.push.PushRegistration
import expo.modules.tsynapsenative.push.PushSeal
import expo.modules.tsynapsenative.push.PushTokens
import expo.modules.tsynapsenative.push.ReadMessages
import expo.modules.tsynapsenative.push.Receipts
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.RootShell
import expo.modules.tsynapsenative.root.SelfSetup
import expo.modules.tsynapsenative.root.SetupStep
import expo.modules.tsynapsenative.schedule.WorkSchedule
import expo.modules.tsynapsenative.screenshots.ScreenshotFolder
import expo.modules.tsynapsenative.screenshots.ScreenshotMemory
import expo.modules.tsynapsenative.screenshots.Screenshots
import expo.modules.tsynapsenative.share.ShareTargets
import expo.modules.tsynapsenative.shell.Shells
import expo.modules.tsynapsenative.shelves.ShelfDelivery
import expo.modules.tsynapsenative.shelves.ShelfSender
import expo.modules.tsynapsenative.storage.KeptMessages
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.Removals
import expo.modules.tsynapsenative.storage.SentReport
import expo.modules.tsynapsenative.storage.ServiceDatabase
import expo.modules.tsynapsenative.storage.ServiceSettings
import expo.modules.tsynapsenative.storage.SettingName
import expo.modules.tsynapsenative.storage.ShownNotifications
import expo.modules.tsynapsenative.tags.TagApi
import expo.modules.tsynapsenative.tiles.TileMemory
import expo.modules.tsynapsenative.tiles.WakeApi
import expo.modules.tsynapsenative.tiles.Waker
import expo.modules.tsynapsenative.transfers.FileApi
import expo.modules.tsynapsenative.transfers.Inbox
import expo.modules.tsynapsenative.transfers.Transfers
import expo.modules.tsynapsenative.transfers.WifiRule
import expo.modules.tsynapsenative.update.AppDownload
import expo.modules.tsynapsenative.update.AppInstaller
import expo.modules.tsynapsenative.update.AppTrials
import expo.modules.tsynapsenative.update.Rest
import expo.modules.tsynapsenative.update.RootInstaller
import expo.modules.tsynapsenative.update.UpdateMemory
import expo.modules.tsynapsenative.update.Updates
import expo.modules.tsynapsenative.upkeep.PhoneRoot
import expo.modules.tsynapsenative.upkeep.PhoneSetup
import expo.modules.tsynapsenative.upkeep.listenerCareOf
import expo.modules.tsynapsenative.widgets.Widgets
import expo.modules.tsynapsenative.wireless.AdbAnnouncements
import expo.modules.tsynapsenative.wireless.AdbMemory
import expo.modules.tsynapsenative.wireless.AdbPort
import expo.modules.tsynapsenative.wireless.AdbPortCall
import expo.modules.tsynapsenative.wireless.AdbPortReporter
import expo.modules.tsynapsenative.wireless.AdbReportSchedule
import expo.modules.tsynapsenative.wireless.AdbService
import expo.modules.tsynapsenative.wireless.BootModule
import expo.modules.tsynapsenative.wireless.DebuggingSwitch
import expo.modules.tsynapsenative.wireless.Pairing
import expo.modules.tsynapsenative.wireless.PairingApi
import expo.modules.tsynapsenative.wireless.PortNotice
import expo.modules.tsynapsenative.wireless.PortWatch
import expo.modules.tsynapsenative.wireless.WirelessAdb
import expo.modules.tsynapsenative.wireless.WirelessDebugging
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import java.io.File
import java.net.InetAddress

private const val TIME_FOR_A_TAP = 20_000L
private const val TIME_TO_PAIR = 60_000L
private const val TIME_FOR_AN_ANSWER = 6_000L
private const val UNTIL_ANDROID_HAS_TIDIED_UP = 5_000L

internal class Services(
  private val context: Context,
  pushTokens: PushTokens = FirebasePushTokens(context),
  private val scope: CoroutineScope = CoroutineScope(SupervisorJob() + Dispatchers.Default),
  searchPath: String = System.getenv("PATH").orEmpty(),
) {
  private val database = ServiceDatabase(context)
  private val schedule = WorkSchedule(context)
  private val tunnel = TailscaleTunnel(context)

  val settings = ServiceSettings(database)
  val outbox = Outbox(database)
  val tailscale = Tailscale(context)
  val tailnet = TailnetLink(settings, tunnel, tailscale)

  private val tailnetGuard = TailnetGuard(tunnel, settings::hubIsOnTailnet)
  val kept = KeptMessages(database, waitUntil = WaitingMark(context)::setWaitsUntil)
  private val hub = HubLink(HubApi(tailnetGuard), settings, ::forgetWhatThisHubSent)
  private val pause = DeliveryPause()
  private val removals = Removals(database)
  private val receipts = Receipts(removals, schedule::deliver)
  private val rootMemory = RootMemory(database)
  private val oneTimeCodes = OneTimeCodes(context, areWanted = rootMemory::sendsCodes)
  private val delivery = OutboxDelivery(
    outbox = outbox,
    hub = hub,
    sent = SentReport(database),
    removals = RemovalReport(removals, hub),
    state = { if (MirrorListener.isAllowed(context)) "ok" else "no-access" },
    missesCodes = oneTimeCodes::areMissed,
    pause = pause,
  )
  private val thisApp = AppOnPhone(context.packageName, Process.myUid())
  private val rootShell = RootShell(scope, searchPath)
  private val root = RootAccess(rootShell, rootMemory)
  private val updateMemory = UpdateMemory(database)
  private val adbPort = AdbPort(settings)
  private val adbReports = AdbReportSchedule(context)
  private val announcements = AdbAnnouncements(context)
  private val debuggingSwitch = DebuggingSwitch(context) { adbPort.debuggingIsOff() }
  private val wirelessDebugging = WirelessDebugging(debuggingSwitch::mayBeOn, announcements.follow(AdbService.CONNECT))

  private val phoneSetup = PhoneSetup(
    context = context,
    app = thisApp,
    memory = rootMemory,
    codes = oneTimeCodes,
    updatesByItself = updateMemory::isByItself,
    keepsTailscale = tailnet::isKeptUp,
  )
  private val selfSetup = SelfSetup(root, rootMemory, phoneSetup)
  val mirrorState = MirrorState(outbox, context.packageManager, oneTimeCodes)
  val atWork = AtWorkNotice(context, settings)
  val seal = PushSeal(settings)
  val push = PushRegistration(settings, hub, pushTokens, seal, showsWork = ::wantsWork)
  val battery = BatteryReporter(settings, hub) { Battery.measure(context) }
  val phoneState = PhoneStateReporter(settings, hub) { PhoneState.read(context) }
  val use = UseReporter(settings, PhoneScreen(context), scope, MirrorListener::isConnected, hub::tellUse)
  val portWatch = PortWatch(adbPort::look, PortNotice(context), schedule::watchAdbPort)
  val wirelessAdb = WirelessAdb(
    settings = settings,
    memory = AdbMemory(database),
    root = root,
    module = BootModule(context),
    wish = File(context.createDeviceProtectedStorageContext().noBackupFilesDir, "adb-after-restart"),
    tailnetAddress = tunnel::address,
    look = adbPort::look,
    watch = portWatch,
    changed = adbReports::now,
    note = rootMemory::note,
    debuggingIsOff = adbPort::debuggingIsOff,
  )
  val phoneRoot = PhoneRoot(
    access = root,
    memory = rootMemory,
    setup = selfSetup,
    adb = wirelessAdb,
    listener = listenerCareOf(context, thisApp, root, rootMemory) { selfSetup.put(SetupStep.ACCESS) },
    hideCodes = RootCommand.hideCodes(thisApp),
    codesCanBeHidden = oneTimeCodes.canBeHidden,
    listenForCopies = { clipboard.copiesOut.listen() },
    leaveCopies = { clipboard.copiesOut.turnOff() },
    repeat = schedule::keepUp,
  )
  val neighbours = NeighbourReporter(settings, hub, root, LocalNetworks(context)::now)
  val adbReporter = AdbPortReporter(
    settings = settings,
    hub = hub,
    call = AdbPortCall(tailnetGuard),
    look = adbPort::look,
    wirelessDebuggingPort = wirelessDebugging::port,
    wirelessDebugging = debuggingSwitch::state,
    opensItself = root::isOn,
  )
  private val reader = NotificationReader(context.packageManager, offers = settings::takesAnswersFromElsewhere)
  val mirror = NotificationMirror(
    filter = NotificationFilter(context.packageName),
    reader = reader,
    keeper = NotificationKeeper(ShownNotifications(database), outbox, removals),
    delivery = delivery,
    pause = pause,
    scope = scope,
    inOrder = Dispatchers.IO.limitedParallelism(1),
    deliverLater = schedule::deliver,
  )
  private val network: NetworkWatch = NetworkWatch(context, News())
  val connection = HubConnection(context, settings, hub, tailnet, root, rootMemory, thisApp, network::hasInternet, schedule::lookForTheHub)
  private val wifi: WifiRule = WifiRule(network::isMetered, settings::largeFilesOverMobileData)
  private val screenshotMemory = ScreenshotMemory(database)
  val transfers: Transfers = Transfers(
    context = context,
    database = database,
    tailnetGuard = tailnetGuard,
    settings = settings,
    hub = hub,
    scope = scope,
    wifi = wifi,
    tailnetAddress = { tunnel.address()?.let(InetAddress::getByName) },
    tellLater = schedule::tellAboutGroupsLater,
    isReadElsewhere = screenshotMemory::reads,
  )
  val screenshots = Screenshots(
    memory = screenshotMemory,
    folder = ScreenshotFolder(context.contentResolver),
    delivery = ShelfDelivery(ShelfSender(FileApi(tailnetGuard), Documents(context)), hub, wifi::holdsBack),
    held = transfers.held,
    hubUrl = settings::hubUrl,
    watch = schedule,
  )
  val cameraPhotos = cameraPhotosOf(context, database, tailnetGuard, hub, settings::hubUrl, network::isMetered, schedule)
  val inbox: Inbox = Inbox(context, settings, hub, transfers)
  val facts = FactsReporter(settings, hub) { PhoneFacts.read(context, receivesFiles = inbox.isOpen, receivesCopies = settings.takesCopies) }
  val shareTargets = ShareTargets(context, settings)
  val appLock = AppLock(settings)
  val widgets = Widgets(context, settings, hub, schedule, opensTheApp = appLock::isOn)
  val sessions = SessionApi(tailnetGuard, settings::hubUrl)
  private val quickCalls = HubCalls(tailnetGuard, settings::hubUrl, TIME_FOR_A_TAP)
  val answers = Answers(settings, sessions, ChatApi(quickCalls), scope)
  val bubbles = Bubbles(
    context = context,
    settings = settings,
    api = sessions,
    answers = answers,
    scope = scope,
    tellRead = receipts::read,
    forgetMessages = kept::forgetSession,
    settleLater = schedule::settleBubblesLater,
    allowWithRoot = { root.allow(RootCommand.allowBubbles(thisApp), RootDeed.BUBBLES_ALLOWED) },
  )
  private val shade = MessageShade(context, gaveWay = kept::forget)
  val readMessages = ReadMessages(shade, kept, bubbles, receipts, scope)
  val arriving = ArrivingMessages(
    context = context,
    kept = kept,
    shade = shade,
    bubbles = bubbles,
    receipts = receipts,
    wasRead = readMessages::wasRead,
    endsAnOutage = connection.watch::endsAnOutage,
    blink = schedule::blink,
    settings = settings,
    askWhatIsOver = schedule::askWhatIsOver,
  )
  val lostMessages = LostMessages(settings, hub, shade, removals, show = arriving::show)
  val lockFromElsewhere = LockFromElsewhere(context, settings, hub, appLock, widgets, schedule)
  private val onlookersNotice = OnlookersNotice(context, settings::deviceId)
  val onlookers = Onlookers(settings, hub, onlookersNotice)
  val mockLocations = mockLocationsOf(context, database, settings, hub, scope, schedule::deliver) {
    root.allow(RootCommand.allowMockLocation(thisApp), RootDeed.MOCK_LOCATION)
  }
  private val catchUp = CatchUp(push, lostMessages, lockFromElsewhere, mockLocations, scope)
  val messagesBack =
    MessagesBack(settings, hub, kept, { Channels.isShown(context, it.channel) }, arriving::showAgain, arriving::takeAway)
  val tags = TagApi(quickCalls)
  val clipboard: SharedClipboard = SharedClipboard(
    context = context,
    settings = settings,
    calls = quickCalls,
    network = network,
    phone = PhoneWithRoot(thisApp, File(context.packageCodePath), root, rootMemory),
    scope = scope,
    lookSoon = schedule::takeCopy,
  )
  val answersFromElsewhere = AnswersFromElsewhere(
    context = context,
    api = AnswerApi(quickCalls.within(TIME_FOR_AN_ANSWER)),
    reader = reader,
    isOn = settings::takesAnswersFromElsewhere,
    deviceId = { if (hub.knowsThisDevice()) settings.deviceId else null },
    shown = MirrorListener::shownNow,
  )
  val waker = Waker(TileMemory(database, SettingName.WAKE_TILE), WakeApi(quickCalls), hasHub = { settings.hubUrl != null }, scope)
  val commands = Commands(database, settings, quickCalls, scope, appLock, widgets)
  val explorer = Explorer(PhoneStorage(context), ::asPeopleCount, ::typeByEnding, scope, File(context.cacheDir, "looked-into"))
  val explorerJobs = ExplorerJobs(explorer, PartNotes(File(context.noBackupFilesDir, "explorer-parts")), scope, schedule::workOnFiles)
  val shells = Shells(context, scope, rootShell::program, noteRoot = { rootMemory.note(RootDeed.SHELL_OPENED) })
  val rest = Rest({ transfers.engine.isMoving || explorerJobs.isBusy || shells.isAnyOpen || mockLocations.isRunning })
  val failures = AppFailures(context, database)
  val updates = Updates(
    context = context,
    hubUrl = settings::hubUrl,
    hub = hub,
    download = AppDownload(context.cacheDir, FileApi(tailnetGuard)),
    memory = updateMemory,
    trials = AppTrials(hub, database, failures),
    installer = RootInstaller(thisApp, root, rootMemory, AppInstaller(context)),
    openAgain = ::openAgain,
    plans = schedule,
    rest = rest,
    failures = failures,
    mayMove = { !network.isMetered || settings.largeFilesOverMobileData },
  )

  init {
    scope.launch { inbox.follow(transfers.endings) }
    scope.launch(Dispatchers.IO) { updates.processStarted() }
    mockLocations.processStarted()
  }

  fun useHub(hubUrl: String, before: String? = null) {
    if (settings.useHub(hubUrl, before)) {
      connection.hubChanged()
      kept.forgetAll()
      atWork.forget()
      onlookersNotice.forget()
      shareTargets.clear()
      clipboard.hubChanged()
      bubbles.clear()
      answers.hubChanged()
      scope.launch { mockLocations.hubChanged() }
      widgets.paint()
    }
    start()
  }

  fun start() {
    if (settings.hubUrl == null) return
    settings.forgetSentPushToken()
    network.start()
    MirrorListener.bindAgain(context)
    schedule.start(settings.connectionServiceEnabled)
    schedule.keepUp(withRoot = root.isOn)
    adbReports.start()
    debuggingSwitch.follow(adbReports::now)
    transfers.look()
    screenshots.start()
    cameraPhotos.start()
    use.look()
  }

  fun listenerConnected(active: List<StatusBarNotification>, standingOf: (StatusBarNotification) -> Standing = { Standing() }) {
    network.start()
    scope.launch { clipboard.copiesOut.listen() }
    mirror.listenerConnected(active, standingOf)
    use.look()
  }

  fun messageWasRefused() {
    logInfo("a push message without the seal of the hub was refused")
    lostMessages.wereLost()
    settings.forgetSentPushToken()
    schedule.bringBackMessages()
  }

  private fun forgetWhatThisHubSent() {
    kept.forgetAll()
    clipboard.pictures.dropAllBut(null)
    settings.messagesLostSince = null
  }

  val worksWhileThePhoneSleeps: Boolean get() = phoneSetup.worksWhileThePhoneSleeps()
  val hasNews: Boolean get() = delivery.isDue

  fun keepListening() = MirrorListener.bindIfAway(context)

  fun newPairing(nodeId: String): Pairing {
    val api = PairingApi(quickCalls.within(TIME_TO_PAIR)) { if (hub.knowsThisDevice()) settings.deviceId else null }
    return Pairing(announcements.follow(AdbService.PAIRING), { port, code -> api.pair(nodeId, port, code) })
  }

  fun reportAdbNow() = adbReports.now()

  fun appIsInFront(inFront: Boolean) {
    updates.appIsInFront(inFront)
    transfers.appIsInFront(inFront)
    use.appIsInFront(inFront)
    if (!inFront) return
    bubbles.appCameToFront()
    scope.launch { push.register() }
    scope.launch { mockLocations.giveBackWhatIsLeft() }
  }

  fun languageChanged() {
    scope.launch { widgets.paint() }
  }

  private fun wantsWork(): Boolean = atWork.isOn || widgets.showsAgents

  fun showAgentsAtWork(work: AgentsAtWork) {
    atWork.show(work)
    if (widgets.showsAgents) widgets.refreshSoon()
    if (!wantsWork()) schedule.deliver()
  }

  fun startAfterRestart(isNewVersion: Boolean = false) {
    if (isNewVersion) updates.wasReplaced()
    connection.watch.forget()
    updates.phoneStarted()
    schedule.showMessagesAgain(delayMillis = if (isNewVersion) UNTIL_ANDROID_HAS_TIDIED_UP else 0)
    transfers.tellAgain()
    start()
  }

  private fun openAgain() {
    val screen = context.packageManager.getLaunchIntentForPackage(context.packageName)?.component ?: return
    if (root.isOn) scope.launch { root.run(RootCommand.openApp(thisApp, screen.className)) }
  }

  fun useConnectionService(enabled: Boolean) {
    settings.connectionServiceEnabled = enabled
    if (!enabled) connection.watch.forget()
    start()
  }

  fun useConnectionNotices(enabled: Boolean) {
    settings.connectionNoticesEnabled = enabled
    if (!enabled) connection.watch.forget()
  }

  fun letLargeFilesUseMobileData(enabled: Boolean) {
    settings.largeFilesOverMobileData = enabled
    transfers.look()
  }

  fun fetchFiles(enabled: Boolean) {
    settings.fetchesFiles = enabled
    lookForFiles()
  }

  fun takeCopies(enabled: Boolean) = clipboard.takeCopies(enabled).also { schedule.lookForFiles() }

  fun lookForFiles() {
    schedule.lookForFiles()
    scope.launch { inbox.look() }
  }

  fun transfersWithNetwork(): Transfers {
    network.start()
    return transfers
  }

  suspend fun deliver(): Boolean {
    val delivered = delivery.deliverAll()
    return catchUp.now() && delivered
  }

  private inner class News : NetworkNews {
    override fun arrived() {
      mirror.networkArrived()
      catchUp.networkArrived()
      transfers.engine.wake()
      widgets.refreshSoon()
      tailnet.changed()
    }

    override fun lost() = tailnet.changed()

    override fun networkChanged() = connection.earlyLook.networkChanged()

    override fun tailnetCameUp() {
      tailnet.cameUp()
      clipboard.arrivals.tailnetCameUp()
    }

    override fun costChanged() {
      transfers.look()
      cameraPhotos.phoneChanged()
    }
  }

  companion object {
    @Volatile
    private var current: Services? = null

    fun of(context: Context): Services = current ?: synchronized(this) {
      current ?: Services(context.applicationContext).also { current = it }
    }

    fun replace(services: Services?) {
      current = services
    }
  }
}
