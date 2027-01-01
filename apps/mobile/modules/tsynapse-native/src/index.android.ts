import { requireNativeModule, type NativeModule } from 'expo';

import { aloud } from './aloud-module';
import type { OwnerKey } from './owner-key';
import { phoneShells } from './shell-module';
import type { CameraPhotos, Screenshots } from './to-computers';
import type {
  CommandTile,
  AppUpdates,
  AppUpdateState,
  Documents,
  EndedTransfer,
  NativeTransfer,
  NativeTransfers,
  NfcTags,
  OpenedMessage,
  PhoneClipboard,
  PhoneExplorer,
  PhoneRoot,
  RootResult,
  ServiceState,
  SessionBubbles,
  ShareTarget,
  TailnetState,
  TsynapseNative,
  WidgetKind,
  PairingStart,
  WirelessAdbState,
  WakeTiles,
} from './types';

export type * from './aloud';
export type * from './owner-key';
export type * from './phone-shells';
export type * from './to-computers';
export type * from './types';

type AndroidEvents = { onMessageOpened: () => void; onTailnetChanged: () => void };

declare class AndroidModule extends NativeModule<AndroidEvents> {
  getHubUrl(): string | null;
  setHubUrl(hubUrl: string, before: string | null): void;
  start(): void;
  getState(): Promise<ServiceState>;
  setConnectionService(enabled: boolean): void;
  setConnectionNotices(enabled: boolean): void;
  letLargeFilesUseMobileData(enabled: boolean): void;
  takeAnswersFromElsewhere(enabled: boolean): void;
  setFetchesFiles(enabled: boolean): void;
  tellsUse(): boolean;
  tellUse(enabled: boolean): void;
  askForNotifications(): Promise<{ readonly granted: boolean; readonly canAskAgain: boolean }>;
  openNotificationSettings(): boolean;
  openApprovalSettings(): boolean;
  openCodeSettings(): boolean;
  openAtWorkSettings(): boolean;
  openKindSettings(appId: string, channelId: string): boolean;
  openMirrorSettings(): boolean;
  openAppInfo(): boolean;
  askForUnrestrictedBattery(): boolean;
  sendWaiting(): void;
  keepCodesHere(): void;
  openTailscale(): boolean;
  connectTailscale(): void;
  connectTailscaleIfOff(): void;
  getTailnet(): TailnetState;
  disconnectTailscale(): void;
  setColor(color: string): void;
  fadeOutPicture(): Promise<void>;
  hideContentInRecentApps(hidden: boolean): void;
  isInFront(): boolean;
  timeSinceStart(): number;
  processStartedAt(): number;
  canChooseLanguage(): boolean;
  chosenLanguage(): string | null;
  chooseLanguage(language: string | null): void;
  takeOpenedMessage(): OpenedMessage | null;
  setPageOnScreen(path: string | null): void;
  readWirelessAdb(): Promise<WirelessAdbState | null>;
  askRootAboutAdb(): Promise<RootResult>;
  verifyAdbPort(port: number): Promise<RootResult>;
  openAdbPort(port: number): Promise<RootResult>;
  closeAdbPort(): Promise<RootResult>;
  openDeveloperOptions(): boolean;
  openMockLocationChoice(): boolean;
  canPairItself(): boolean;
  openWirelessDebugging(): boolean;
  pairWithComputer(nodeId: string, name: string): PairingStart;
  canAddWidgets(): boolean;
  addWidget(kind: WidgetKind): boolean;
}

declare class DocumentsModule extends NativeModule {
  pick: Documents['pick'];
  pickFolder: Documents['pickFolder'];
  putDown: Documents['putDown'];
}

declare class ExplorerModule extends NativeModule<{
  onJobChanged: (event: { readonly jobId: string }) => void;
}> {
  places: PhoneExplorer['places'];
  list: PhoneExplorer['list'];
  look: PhoneExplorer['look'];
  addressOf: PhoneExplorer['addressOf'];
  thumbnail: PhoneExplorer['thumbnail'];
  makeFolder: PhoneExplorer['makeFolder'];
  rename: PhoneExplorer['rename'];
  start: PhoneExplorer['start'];
  jobs: PhoneExplorer['jobs'];
  answer: PhoneExplorer['answer'];
  undo: PhoneExplorer['undo'];
  stop: PhoneExplorer['stop'];
  openAllFilesAccess: PhoneExplorer['openAllFilesAccess'];
}

declare class ShareModule extends NativeModule<{ onShared: () => void }> {
  take: ShareTarget['take'];
  setTargets: ShareTarget['setTargets'];
}

type TransferEvents = {
  onChanged: (event: { readonly transfers: readonly NativeTransfer[] }) => void;
  onEnded: (transfer: EndedTransfer) => void;
};

declare class TransfersModule extends NativeModule<TransferEvents> {
  list: NativeTransfers['list'];
  takeOver: NativeTransfers['takeOver'];
  wake: NativeTransfers['wake'];
  handsOutFiles: NativeTransfers['handsOutFiles'];
  upload: NativeTransfers['upload'];
  download: NativeTransfers['download'];
  choose: NativeTransfers['choose'];
  pause: NativeTransfers['pause'];
  resume: NativeTransfers['resume'];
  takeTheHub: NativeTransfers['takeTheHub'];
  allowMobileData: NativeTransfers['allowMobileData'];
  open: NativeTransfers['open'];
  openAddress: NativeTransfers['openAddress'];
  share: NativeTransfers['share'];
  cancel: NativeTransfers['cancel'];
}

declare class RootModule extends NativeModule {
  turnOn: PhoneRoot['turnOn'];
  turnOff: PhoneRoot['turnOff'];
  sendCodes: PhoneRoot['sendCodes'];
  setUp: PhoneRoot['setUp'];
}

declare class CameraModule extends NativeModule<{ onChanged: () => void }> {
  read: CameraPhotos['read'];
  askForAccess: CameraPhotos['askForAccess'];
  choose: CameraPhotos['choose'];
  turnOff: CameraPhotos['turnOff'];
}

declare class ScreenshotsModule extends NativeModule {
  read: Screenshots['read'];
  turnOn: Screenshots['turnOn'];
  turnOff: Screenshots['turnOff'];
}

declare class BubbleModule extends NativeModule<{ onLockAsked: () => void }> {
  isSupported: SessionBubbles['isSupported'];
  open: SessionBubbles['open'];
  remove: SessionBubbles['remove'];
  openSettings: SessionBubbles['openSettings'];
  useLock: SessionBubbles['useLock'];
  takeLockRequest: SessionBubbles['takeLockRequest'];
  unsentAnswers: SessionBubbles['unsentAnswers'];
  takeAnswer: SessionBubbles['takeAnswer'];
}

declare class TagsModule extends NativeModule {
  readState: NfcTags['readState'];
  write: NfcTags['write'];
  stop: NfcTags['stop'];
  openSettings: NfcTags['openSettings'];
}

declare class OwnerKeyModule extends NativeModule {
  read: OwnerKey['read'];
  create: OwnerKey['create'];
  sign: OwnerKey['sign'];
}

declare class TilesModule extends NativeModule {
  chosen: WakeTiles['chosen'];
  choose: WakeTiles['choose'];
  chosenCommand: CommandTile['chosen'];
  chooseCommand: CommandTile['choose'];
}

declare class ClipboardModule extends NativeModule {
  offer: PhoneClipboard['offer'];
  takesCopies: PhoneClipboard['takesCopies'];
  takeCopies: PhoneClipboard['takeCopies'];
  sendsCopies: PhoneClipboard['sendsCopies'];
  sendCopies: PhoneClipboard['sendCopies'];
  trustedApps: PhoneClipboard['trustedApps'];
  forgetApp: PhoneClipboard['forgetApp'];
  hasTile: PhoneClipboard['hasTile'];
  addTile: PhoneClipboard['addTile'];
}

declare class UpdatesModule extends NativeModule<{ onChanged: (state: AppUpdateState) => void }> {
  read: AppUpdates['read'];
  look: AppUpdates['look'];
  installNow: AppUpdates['installNow'];
  later: AppUpdates['later'];
  setByItself: AppUpdates['setByItself'];
  setUnfinishedWork: AppUpdates['setUnfinishedWork'];
  pageFailed: AppUpdates['pageFailed'];
  appFailed: AppUpdates['appFailed'];
  isOnCall: AppUpdates['isOnCall'];
  openInstallPermission: AppUpdates['openInstallPermission'];
}

const android = requireNativeModule<AndroidModule>('TsynapseNative');
const documents = requireNativeModule<DocumentsModule>('TsynapseDocuments');
const share = requireNativeModule<ShareModule>('TsynapseShare');
const transfers = requireNativeModule<TransfersModule>('TsynapseTransfers');
const camera = requireNativeModule<CameraModule>('TsynapseCamera');
const screenshots = requireNativeModule<ScreenshotsModule>('TsynapseScreenshots');
const root = requireNativeModule<RootModule>('TsynapseRoot');
const bubbles = requireNativeModule<BubbleModule>('TsynapseBubbles');
const tags = requireNativeModule<TagsModule>('TsynapseTags');
const ownerKey = requireNativeModule<OwnerKeyModule>('TsynapseOwnerKey');
const tiles = requireNativeModule<TilesModule>('TsynapseTiles');
const clipboard = requireNativeModule<ClipboardModule>('TsynapseClipboard');
const updates = requireNativeModule<UpdatesModule>('TsynapseUpdates');
const explorer = requireNativeModule<ExplorerModule>('TsynapseExplorer');

async function allowNotifications(): Promise<void> {
  const { granted, canAskAgain } = await android.askForNotifications();
  if (!granted && !canAskAgain) android.openNotificationSettings();
}

export const tsynapseNative: TsynapseNative = {
  hubAddress: {
    get: () => android.getHubUrl(),
    set: (hubUrl, before) => android.setHubUrl(hubUrl, before ?? null),
  },
  services: {
    start: () => android.start(),
    processStartedAt: () => android.processStartedAt(),
    readState: () => android.getState(),
    setConnectionService: (enabled) => android.setConnectionService(enabled),
    setConnectionNotices: (enabled) => android.setConnectionNotices(enabled),
    letLargeFilesUseMobileData: (enabled) => android.letLargeFilesUseMobileData(enabled),
    takeAnswersFromElsewhere: (enabled) => android.takeAnswersFromElsewhere(enabled),
    setFetchesFiles: (enabled) => android.setFetchesFiles(enabled),
    allowNotifications,
    openNotificationSettings: () => android.openNotificationSettings(),
    openApprovalSettings: () => android.openApprovalSettings(),
    openCodeSettings: () => android.openCodeSettings(),
    openAtWorkSettings: () => android.openAtWorkSettings(),
    openKindSettings: (appId, channelId) => android.openKindSettings(appId, channelId),
    openMirrorSettings: () => android.openMirrorSettings(),
    openAppInfo: () => android.openAppInfo(),
    askForUnrestrictedBattery: () => android.askForUnrestrictedBattery(),
    sendWaiting: () => android.sendWaiting(),
    keepCodesHere: () => android.keepCodesHere(),
  },
  use: {
    tells: () => android.tellsUse(),
    tell: (enabled) => android.tellUse(enabled),
  },
  tailscale: {
    readState: () => android.getTailnet(),
    onChanged: (listener) => {
      const subscription = android.addListener('onTailnetChanged', listener);
      return () => subscription.remove();
    },
    connectIfOff: () => android.connectTailscaleIfOff(),
    open: () => android.openTailscale(),
    connect: () => android.connectTailscale(),
    disconnect: () => android.disconnectTailscale(),
  },
  look: {
    setColor: (color) => android.setColor(color),
    fadeOutPicture: () => android.fadeOutPicture(),
  },
  privacy: {
    hideContentInRecentApps: (hidden) => android.hideContentInRecentApps(hidden),
    isInFront: () => android.isInFront(),
    timeSinceStart: () => android.timeSinceStart(),
  },
  language: {
    isSupported: () => android.canChooseLanguage(),
    chosen: () => android.chosenLanguage(),
    choose: (language) => android.chooseLanguage(language),
  },
  push: {
    takeOpened: () => android.takeOpenedMessage(),
    onOpened: (listener) => {
      const subscription = android.addListener('onMessageOpened', listener);
      return () => subscription.remove();
    },
    setPageOnScreen: (path) => android.setPageOnScreen(path),
  },
  root: {
    turnOn: () => root.turnOn(),
    turnOff: () => root.turnOff(),
    sendCodes: (enabled) => root.sendCodes(enabled),
    setUp: (step) => root.setUp(step),
  },
  shells: phoneShells,
  aloud,
  wirelessAdb: {
    readState: () => android.readWirelessAdb(),
    askRoot: () => android.askRootAboutAdb(),
    verify: (port) => android.verifyAdbPort(port),
    open: (port) => android.openAdbPort(port),
    close: () => android.closeAdbPort(),
    openDeveloperOptions: () => android.openDeveloperOptions(),
  },
  mockLocation: { openChoice: () => android.openMockLocationChoice() },
  pairing: {
    isSupported: () => android.canPairItself(),
    start: ({ nodeId, displayName }) => android.pairWithComputer(nodeId, displayName),
    openSettings: () => android.openWirelessDebugging(),
  },
  documents: {
    pick: (multiple) => documents.pick(multiple),
    pickFolder: (mostFiles, mostCounted) => documents.pickFolder(mostFiles, mostCounted),
    putDown: (uri) => documents.putDown(uri),
  },
  share: {
    take: () => share.take(),
    setTargets: (targets) => share.setTargets(targets),
    onShared: (listener) => {
      const subscription = share.addListener('onShared', listener);
      return () => subscription.remove();
    },
  },
  transfers: {
    list: () => transfers.list(),
    onChanged: (listener) => {
      const subscription = transfers.addListener('onChanged', (event) => listener(event.transfers));
      return () => subscription.remove();
    },
    onEnded: (listener) => {
      const subscription = transfers.addListener('onEnded', listener);
      return () => subscription.remove();
    },
    takeOver: (earlier) => transfers.takeOver(earlier),
    wake: () => transfers.wake(),
    handsOutFiles: () => transfers.handsOutFiles(),
    upload: (id, file, options) => transfers.upload(id, file, options),
    download: (files, group) => transfers.download(files, group),
    choose: (id, file) => transfers.choose(id, file),
    pause: (ids) => transfers.pause(ids),
    resume: (ids) => transfers.resume(ids),
    takeTheHub: (ids) => transfers.takeTheHub(ids),
    allowMobileData: (ids) => transfers.allowMobileData(ids),
    open: (id) => transfers.open(id),
    openAddress: (address, mediaType, name) => transfers.openAddress(address, mediaType, name),
    share: (id) => transfers.share(id),
    cancel: (ids) => transfers.cancel(ids),
  },
  camera: {
    read: () => camera.read(),
    onChanged: (listener) => {
      const subscription = camera.addListener('onChanged', listener);
      return () => subscription.remove();
    },
    askForAccess: () => camera.askForAccess(),
    choose: (choice) => camera.choose(choice),
    turnOff: () => camera.turnOff(),
  },
  screenshots: {
    read: () => screenshots.read(),
    turnOn: (computerId, computerName) => screenshots.turnOn(computerId, computerName),
    turnOff: () => screenshots.turnOff(),
  },
  widgets: {
    canAdd: () => android.canAddWidgets(),
    add: (kind) => android.addWidget(kind),
  },
  bubbles: {
    isSupported: () => bubbles.isSupported(),
    open: (sessionId, title) => bubbles.open(sessionId, title),
    remove: (sessionId, withDraft) => bubbles.remove(sessionId, withDraft),
    openSettings: () => bubbles.openSettings(),
    useLock: (minutes) => bubbles.useLock(minutes),
    takeLockRequest: () => bubbles.takeLockRequest(),
    onLockAsked: (listener) => {
      const subscription = bubbles.addListener('onLockAsked', listener);
      return () => subscription.remove();
    },
    unsentAnswers: () => bubbles.unsentAnswers(),
    takeAnswer: (name, text) => bubbles.takeAnswer(name, text),
  },
  tags: {
    readState: () => tags.readState(),
    write: (code, overwrite) => tags.write(code, overwrite),
    stop: () => tags.stop(),
    openSettings: () => tags.openSettings(),
  },
  ownerKey: {
    read: () => ownerKey.read(),
    create: () => ownerKey.create(),
    sign: (statement, cancel) => ownerKey.sign(statement, cancel),
  },
  tiles: {
    chosen: () => tiles.chosen(),
    choose: (computerId, computerName) => tiles.choose(computerId, computerName),
  },
  commandTile: {
    chosen: () => tiles.chosenCommand(),
    choose: (jobId, name) => tiles.chooseCommand(jobId, name),
  },
  clipboard: {
    offer: (isShared) => clipboard.offer(isShared),
    takesCopies: () => clipboard.takesCopies(),
    takeCopies: (enabled) => clipboard.takeCopies(enabled),
    sendsCopies: () => clipboard.sendsCopies(),
    sendCopies: (enabled) => clipboard.sendCopies(enabled),
    trustedApps: () => clipboard.trustedApps(),
    forgetApp: (packageName) => clipboard.forgetApp(packageName),
    hasTile: () => clipboard.hasTile(),
    addTile: () => clipboard.addTile(),
  },
  updates: {
    read: () => updates.read(),
    onChanged: (listener) => {
      const subscription = updates.addListener('onChanged', listener);
      return () => subscription.remove();
    },
    look: () => updates.look(),
    installNow: () => updates.installNow(),
    later: () => updates.later(),
    setByItself: (enabled) => updates.setByItself(enabled),
    setUnfinishedWork: (unfinished) => updates.setUnfinishedWork(unfinished),
    pageFailed: () => updates.pageFailed(),
    appFailed: () => updates.appFailed(),
    isOnCall: () => updates.isOnCall(),
    openInstallPermission: () => updates.openInstallPermission(),
  },
  explorer: {
    places: () => explorer.places(),
    list: (request) => explorer.list(request),
    look: (placeId, path) => explorer.look(placeId, path),
    addressOf: (placeId, path) => explorer.addressOf(placeId, path),
    thumbnail: (placeId, path) => explorer.thumbnail(placeId, path),
    makeFolder: (placeId, path, name) => explorer.makeFolder(placeId, path, name),
    rename: (placeId, path, name) => explorer.rename(placeId, path, name),
    start: (job) => explorer.start(job),
    jobs: () => explorer.jobs(),
    answer: (jobId, whenThere, forAll) => explorer.answer(jobId, whenThere, forAll),
    undo: (jobId) => explorer.undo(jobId),
    stop: (jobId) => explorer.stop(jobId),
    onJobChanged: (listener) => {
      const subscription = explorer.addListener('onJobChanged', ({ jobId }) => listener(jobId));
      return () => subscription.remove();
    },
    openAllFilesAccess: () => explorer.openAllFilesAccess(),
  },
};
