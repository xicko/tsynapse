package expo.modules.tsynapsenative

import android.content.Context
import android.database.sqlite.SQLiteException
import android.os.Process
import android.service.notification.StatusBarNotification
import expo.modules.tsynapsenative.atwork.AgentsAtWork
import expo.modules.tsynapsenative.atwork.AtWorkNotice
import expo.modules.tsynapsenative.battery.Battery
import expo.modules.tsynapsenative.battery.BatteryReporter
import expo.modules.tsynapsenative.bubble.Answers
import expo.modules.tsynapsenative.bubble.AppLock
import expo.modules.tsynapsenative.bubble.Bubbles
import expo.modules.tsynapsenative.bubble.SessionApi
import expo.modules.tsynapsenative.clipboard.Arrivals
import expo.modules.tsynapsenative.clipboard.ClipApi
import expo.modules.tsynapsenative.clipboard.TrustedApps
import expo.modules.tsynapsenative.clipboard.WaysToSend
import expo.modules.tsynapsenative.commands.CommandApi
import expo.modules.tsynapsenative.commands.Presser
import expo.modules.tsynapsenative.connection.ConnectionNotice
import expo.modules.tsynapsenative.connection.HubWatch
import expo.modules.tsynapsenative.connection.TailnetLink
import expo.modules.tsynapsenative.connection.Tailscale
import expo.modules.tsynapsenative.device.FactsReporter
import expo.modules.tsynapsenative.device.PhoneFacts
import expo.modules.tsynapsenative.documents.Documents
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
import expo.modules.tsynapsenative.mirror.Delivery
import expo.modules.tsynapsenative.mirror.DeliveryPause
import expo.modules.tsynapsenative.mirror.MirrorListener
import expo.modules.tsynapsenative.mirror.MirrorState
import expo.modules.tsynapsenative.mirror.NotificationFilter
import expo.modules.tsynapsenative.mirror.NotificationKeeper
import expo.modules.tsynapsenative.mirror.NotificationMirror
import expo.modules.tsynapsenative.mirror.NotificationReader
import expo.modules.tsynapsenative.mirror.OneTimeCodes
import expo.modules.tsynapsenative.mirror.RemovalReport
import expo.modules.tsynapsenative.neighbours.LocalNetworks
import expo.modules.tsynapsenative.neighbours.NeighbourReporter
import expo.modules.tsynapsenative.push.CatchUp
import expo.modules.tsynapsenative.push.Channels
import expo.modules.tsynapsenative.push.FirebasePushTokens
import expo.modules.tsynapsenative.push.LostMessages
import expo.modules.tsynapsenative.push.MessageShade
import expo.modules.tsynapsenative.push.MessagesBack
import expo.modules.tsynapsenative.push.OnScreen
import expo.modules.tsynapsenative.push.PushRegistration
import expo.modules.tsynapsenative.push.PushTokens
import expo.modules.tsynapsenative.push.PushedMessage
import expo.modules.tsynapsenative.push.ReadMessage
import expo.modules.tsynapsenative.push.Withdrawal
import expo.modules.tsynapsenative.push.asRead
import expo.modules.tsynapsenative.push.toKeep
import expo.modules.tsynapsenative.ring.Way
import expo.modules.tsynapsenative.ring.ringing
import expo.modules.tsynapsenative.root.AppOnPhone
import expo.modules.tsynapsenative.root.RootAccess
import expo.modules.tsynapsenative.root.RootCommand
import expo.modules.tsynapsenative.root.RootDeed
import expo.modules.tsynapsenative.root.RootMemory
import expo.modules.tsynapsenative.root.RootResult
import expo.modules.tsynapsenative.root.RootShell
import expo.modules.tsynapsenative.root.SelfSetup
import expo.modules.tsynapsenative.root.SetupStep
import expo.modules.tsynapsenative.schedule.WorkSchedule
import expo.modules.tsynapsenative.screenshots.ScreenshotFolder
import expo.modules.tsynapsenative.screenshots.ScreenshotMemory
import expo.modules.tsynapsenative.screenshots.ScreenshotSender
import expo.modules.tsynapsenative.screenshots.Screenshots
import expo.modules.tsynapsenative.share.ShareTargets
import expo.modules.tsynapsenative.storage.Connection
import expo.modules.tsynapsenative.storage.KeptMessages
import expo.modules.tsynapsenative.storage.Outbox
import expo.modules.tsynapsenative.storage.RemovalKind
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
import expo.modules.tsynapsenative.update.Rest
import expo.modules.tsynapsenative.update.RootInstaller
import expo.modules.tsynapsenative.update.UpdateMemory
import expo.modules.tsynapsenative.update.Updates
import expo.modules.tsynapsenative.upkeep.ListenerCare
import expo.modules.tsynapsenative.upkeep.PhoneRoot
import expo.modules.tsynapsenative.upkeep.PhoneSetup
import expo.modules.tsynapsenative.widgets.Widgets
import expo.modules.tsynapsenative.wireless.AdbAnnouncements
import expo.modules.tsynapsenative.wireless.AdbMemory
import expo.modules.tsynapsenative.wireless.AdbPort
import expo.modules.tsynapsenative.wireless.AdbPortCall
import expo.modules.tsynapsenative.wireless.AdbPortReporter
import expo.modules.tsynapsenative.wireless.AdbReportSchedule
import expo.modules.tsynapsenative.wireless.AdbService
import expo.modules.tsynapsenative.wireless.BootModule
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
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File

private const val TIME_FOR_A_TAP = 20_000L
private const val TIME_TO_PAIR = 60_000L
private const val TIME_FOR_A_COPY = 8_000L
private const val TIME_FOR_AN_ANSWER = 6_000L
private const val TIME_FOR_ALL_ANSWERS = 18_000L
private const val UNTIL_ANDROID_HAS_TIDIED_UP = 5_000L

internal class Services(
  private val context: Context,
  pushTokens: PushTokens = FirebasePushTokens(context),
  private val scope: CoroutineScope = CoroutineScope(SupervisorJob() + Dispatchers.Default),
  searchPath: String = System.getenv("PATH").orEmpty(),
) {
  private val database = ServiceDatabase(context)
  private val schedule = WorkSchedule(context)
  private val notice = ConnectionNotice(context)
  private val tunnel = TailscaleTunnel(context)

  val settings = ServiceSettings(database)
  val outbox = Outbox(database)
  val tailscale = Tailscale(context)
  val tailnet = TailnetLink(settings, tunnel, tailscale)

  private val tailnetGuard = TailnetGuard(tunnel, settings::hubIsOnTailnet)
  val kept = KeptMessages(database, waitUntil = WaitingMark(context)::setWaitsUntil)
  private val hub = HubLink(HubApi(tailnetGuard), settings, wasSentAway = ::forgetWhatThisHubSent)
  private val pause = DeliveryPause()
  private val removals = Removals(database)
  private val delivery = Delivery(
    outbox = outbox,
    hub = hub,
    sent = SentReport(database),
    removals = RemovalReport(removals, hub),
    state = { if (MirrorListener.isAllowed(context)) "ok" else "no-access" },
    pause = pause,
  )
  private val thisApp = AppOnPhone(context.packageName, Process.myUid())
  private val rootMemory = RootMemory(database)
  private val root = RootAccess(RootShell(scope, searchPath), rootMemory)
  private val updateMemory = UpdateMemory(database)
  private val adbPort = AdbPort(settings)
  private val adbReports = AdbReportSchedule(context)
  private val announcements = AdbAnnouncements(context)
  private val wirelessDebugging = WirelessDebugging(announcements::wirelessDebuggingIsOn, announcements.follow(AdbService.CONNECT))

  private val oneTimeCodes = OneTimeCodes(context)
  private val phoneSetup = PhoneSetup(context, thisApp, rootMemory, oneTimeCodes, updateMemory::isByItself)
  private val selfSetup = SelfSetup(root, rootMemory, phoneSetup)
  val mirrorState = MirrorState(outbox, context.packageManager, oneTimeCodes)
  val atWork = AtWorkNotice(context, settings)
  val push = PushRegistration(settings, hub, pushTokens, showsWork = atWork::isOn)
  val battery = BatteryReporter(settings, hub) { Battery.measure(context) }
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
    listener = ListenerCare(
      root = root,
      memory = rootMemory,
      bindAgain = RootCommand.bindListenerAgain(thisApp, MirrorListener::class.java.name),
      isAllowed = { MirrorListener.isAllowed(context) },
      isConnected = MirrorListener::isConnected,
      askAndroid = { MirrorListener.bindIfAway(context) },
      restoreAccess = { selfSetup.put(SetupStep.ACCESS) },
    ),
    hideCodes = RootCommand.hideCodes(thisApp),
    codesCanBeHidden = oneTimeCodes.canBeHidden,
    repeat = schedule::keepUp,
  )
  val neighbours = NeighbourReporter(settings, hub, root, LocalNetworks(context)::now)
  val adbReporter = AdbPortReporter(settings, hub, AdbPortCall(tailnetGuard), adbPort::look, wirelessDebugging::port)
  val watch = HubWatch(settings, hub, tailnet::connectUnlessUnwanted, notice)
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
    tellLater = schedule::tellAboutGroupsLater,
    isReadElsewhere = screenshotMemory::reads,
  )
  val screenshots = Screenshots(
    memory = screenshotMemory,
    folder = ScreenshotFolder(context.contentResolver),
    sender = ScreenshotSender(FileApi(tailnetGuard), Documents(context)),
    held = transfers.held,
    hub = hub,
    hubUrl = settings::hubUrl,
    waitsForWifi = wifi::holdsBack,
    watch = schedule,
  )
  val inbox: Inbox = Inbox(context, settings, hub, transfers)
  val facts = FactsReporter(settings, hub) { PhoneFacts.read(context, receivesFiles = inbox.isOpen, receivesCopies = settings.takesCopies) }
  val shareTargets = ShareTargets(context, settings)
  val appLock = AppLock(settings)
  val widgets = Widgets(context, settings, hub, opensTheApp = appLock::isOn)
  val sessions = SessionApi(tailnetGuard, settings::hubUrl)
  val answers = Answers(settings, sessions, scope)
  val bubbles = Bubbles(
    context = context,
    settings = settings,
    api = sessions,
    answers = answers,
    scope = scope,
    tellRead = ::tellRead,
    forgetMessages = kept::forgetSession,
    settleLater = schedule::settleBubblesLater,
    allowWithRoot = ::allowBubbles,
  )
  private val shade = MessageShade(context, gaveWay = kept::forget)
  val lostMessages = LostMessages(settings, hub, shade, removals, show = ::showMessage)
  private val catchUp = CatchUp(push, lostMessages, scope)
  val messagesBack = MessagesBack(settings, hub, kept, isShown = { Channels.isShown(context, it.channel) }, showAgain = ::showAgain)
  private val quickCalls = HubCalls(tailnetGuard, settings::hubUrl, TIME_FOR_A_TAP)
  val tags = TagApi(quickCalls)
  val clips = ClipApi(quickCalls)
  val waysToSend = WaysToSend(context, settings)
  val arrivals = Arrivals(context, settings, ClipApi(quickCalls.within(TIME_FOR_A_COPY)), waysToSend)
  private val answersFromElsewhere = AnswersFromElsewhere(
    context = context,
    api = AnswerApi(quickCalls.within(TIME_FOR_AN_ANSWER)),
    reader = reader,
    isOn = settings::takesAnswersFromElsewhere,
    deviceId = { if (hub.knowsThisDevice()) settings.deviceId else null },
    shown = MirrorListener::shownNow,
  )
  val trustedApps = TrustedApps(settings)
  val waker = Waker(TileMemory(database, SettingName.WAKE_TILE), WakeApi(quickCalls), hasHub = { settings.hubUrl != null }, scope)
  private val commands = CommandApi(quickCalls)
  val presser = Presser(
    memory = TileMemory(database, SettingName.COMMAND_TILE),
    api = commands,
    hasHub = { settings.hubUrl != null },
    isLocked = { !appLock.isOpen },
    scope = scope,
  )
  val rest = Rest(transfers.engine::isMoving)
  val updates = Updates(
    context = context,
    hubUrl = settings::hubUrl,
    hub = hub,
    download = AppDownload(context.cacheDir, FileApi(tailnetGuard)),
    memory = updateMemory,
    installer = RootInstaller(thisApp, root, rootMemory, AppInstaller(context)),
    openAgain = ::openAgain,
    plans = schedule,
    rest = rest,
    mayMove = { !network.isMetered || settings.largeFilesOverMobileData },
  )

  init {
    scope.launch { inbox.follow(transfers.endings) }
  }

  fun useHub(hubUrl: String) {
    if (settings.useHub(hubUrl)) {
      notice.hide()
      kept.forgetAll()
      atWork.forget()
      shareTargets.clear()
      waysToSend.offer(isShared = false)
      bubbles.clear()
      answers.hubChanged()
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
    transfers.look()
    screenshots.start()
    use.look()
  }

  fun listenerConnected(active: List<StatusBarNotification>, isSilent: (key: String) -> Boolean = { false }) {
    network.start()
    mirror.listenerConnected(active, isSilent)
    use.look()
  }

  fun showMessage(message: PushedMessage) {
    when {
      bubbles.isOnPage(message) || OnScreen.shows(message) -> message.asRead()?.let(::messageRead)

      else -> {
        if (message.ringing == null && Channels.isShown(context, message.channel)) keep(message)
        if (!bubbles.show(message) && !shade.show(message)) kept.forget(message.key, message.id.orEmpty())
      }
    }
    if (message.ringing == Way.LIGHT) schedule.blink(message.key)
  }

  private fun keep(message: PushedMessage) {
    try {
      kept.keep(message.toKeep(System.currentTimeMillis()))
    } catch (failure: SQLiteException) {
      logFailure("keeping a message for after a restart", failure)
    }
  }

  private fun showAgain(messages: List<PushedMessage>) =
    bubbles.showAgain(messages).forEach { shade.show(it, again = true) }

  fun takeBack(withdrawal: Withdrawal) {
    shade.takeBack(withdrawal)
    bubbles.takeBack(withdrawal)
    kept.forgetSentUntil(withdrawal.keys.associateWith { withdrawal.sentAt })
  }

  fun messageRead(message: ReadMessage) {
    shade.settle()
    kept.forget(message.key, message.id)
    message.sessionId?.let(kept::forgetSession)
    if (message.staysElsewhere) return
    tellRead(message)
    bubbles.wasRead(message)
  }

  fun messageOpened(message: ReadMessage) = afterwards("telling the hub what was opened") { messageRead(message) }

  fun bundleRead(name: String) = afterwards("telling the hub that a bundle was read") {
    val read = shade.takeBundle(name).associate { it.key to it.id }
    kept.forget(read)
    if (read.isNotEmpty() && removals.addAll(RemovalKind.PUSHED, read)) schedule.deliver()
  }

  private fun afterwards(action: String, work: () -> Unit) {
    scope.launch {
      try {
        work()
      } catch (failure: RuntimeException) {
        logFailure(action, failure)
      }
    }
  }

  private fun forgetWhatThisHubSent() {
    kept.forgetAll()
    settings.messagesLostSince = null
  }

  private fun tellRead(message: ReadMessage) {
    if (removals.add(RemovalKind.PUSHED, message.key, message.id)) schedule.deliver()
  }

  val worksWhileThePhoneSleeps: Boolean
    get() = phoneSetup.worksWhileThePhoneSleeps()

  val hasNews: Boolean
    get() = delivery.isDue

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
  }

  fun showAgentsAtWork(work: AgentsAtWork) {
    atWork.show(work)
    if (!atWork.isOn) schedule.deliver()
  }

  fun startAfterRestart(isNewVersion: Boolean = false) {
    if (isNewVersion) updates.wasReplaced()
    forgetAnnouncement()
    updates.phoneStarted()
    schedule.showMessagesAgain(delayMillis = if (isNewVersion) UNTIL_ANDROID_HAS_TIDIED_UP else 0)
    transfers.tellAgain()
    start()
  }

  private suspend fun allowBubbles() {
    if (!root.isOn) return
    val result = RootResult.of(root.run(RootCommand.allowBubbles(thisApp)))
    if (result == RootResult.DONE) rootMemory.note(RootDeed.BUBBLES_ALLOWED)
  }

  private fun openAgain() {
    val screen = context.packageManager.getLaunchIntentForPackage(context.packageName)?.component ?: return
    if (root.isOn) scope.launch { root.run(RootCommand.openApp(thisApp, screen.className)) }
  }

  fun useConnectionService(enabled: Boolean) {
    settings.connectionServiceEnabled = enabled
    if (!enabled) forgetAnnouncement()
    start()
  }

  fun useConnectionNotices(enabled: Boolean) {
    settings.connectionNoticesEnabled = enabled
    if (!enabled) forgetAnnouncement()
  }

  fun letLargeFilesUseMobileData(enabled: Boolean) {
    settings.largeFilesOverMobileData = enabled
    transfers.look()
  }

  fun fetchFiles(enabled: Boolean) {
    settings.fetchesFiles = enabled
    lookForFiles()
  }

  fun takeCopies(enabled: Boolean) {
    settings.takesCopies = enabled
    schedule.lookForFiles()
  }

  fun takeCopy() = schedule.takeCopy()

  fun takeAnswersFromElsewhere(enabled: Boolean) {
    settings.takesAnswersFromElsewhere = enabled
  }

  fun carryOutAnswers() = runBlocking {
    withTimeoutOrNull(TIME_FOR_ALL_ANSWERS) { answersFromElsewhere.carryOut() }
    Unit
  }

  fun lookForFiles() {
    schedule.lookForFiles()
    scope.launch { inbox.look() }
  }

  fun transfersWithNetwork(): Transfers {
    network.start()
    return transfers
  }

  fun sendNow() = mirror.sendNow()

  fun refreshWidgets() {
    if (widgets.areUsed) schedule.refreshWidgets()
  }

  suspend fun pressCommand(id: String) {
    if (!appLock.isOn) {
      widgets.showRunning(id)
      commands.run(id)
    }
    refreshWidgets()
  }

  suspend fun updateWidgets(): Boolean {
    val answered = widgets.refresh()
    widgets.untilNextChange()?.let(schedule::refreshWidgetsLater)
    return answered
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
      refreshWidgets()
      tailnet.changed()
    }

    override fun lost() = tailnet.changed()

    override fun tailnetCameUp() = tailnet.cameUp()

    override fun costChanged() = transfers.look()
  }

  private fun forgetAnnouncement() {
    settings.announcedConnection = Connection.OK
    notice.hide()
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
