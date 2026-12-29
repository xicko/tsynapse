import type {
  AppUpdateState,
  BubbleOutcome,
  OpenedMessage,
  PhoneEntry,
  PhonePlace,
  RootResult,
  RootState,
  ScreenshotState,
  ServiceState,
  SignedStatement,
  StickerResult,
  DirectTarget,
  SharedContent,
  TailnetState,
  TileOutcome,
  TrustedApp,
  TsynapseNative,
  PairingStart,
  UnsentAnswer,
  WirelessAdbState,
} from 'tsynapse-native';

import { changesOfFiles, resetFileJobs } from './fake-file-jobs.ts';

const settled: ServiceState = {
  notificationsAllowed: true,
  approvalsPassDoNotDisturb: false,
  showsAgentsAtWork: true,
  mirrorAllowed: true,
  batteryUnrestricted: true,
  tailscaleInstalled: true,
  pushSetUp: true,
  lastMessageAt: null,
  connectionService: true,
  connectionNotices: true,
  largeFilesOverMobileData: false,
  takesAnswersFromElsewhere: false,
  savesIntoFolders: true,
  fetchesFiles: true,
  waitingNotifications: 0,
  waitingSince: null,
  leftOut: [],
  oneTimeCodesHidden: false,
  missesOneTimeCodes: false,
  packageName: 'com.example.tsynapse',
  root: null,
};

export const rooted: WirelessAdbState = {
  port: 5555,
  access: 'closed',
  afterRestart: 'unknown',
  otherModule: false,
  keptOpen: false,
};

export const rootIs = (use: RootState['use'], change: Partial<RootState> = {}): RootState => ({
  use,
  sendsCodes: true,
  leftAlone: [],
  failed: [],
  done: [],
  ...change,
});

const setUpWithRoot: Partial<ServiceState> = {
  notificationsAllowed: true,
  mirrorAllowed: true,
  batteryUnrestricted: true,
  oneTimeCodesHidden: false,
  missesOneTimeCodes: false,
};

const upToDate: AppUpdateState = {
  step: 'current',
  release: '2026-12-22-0123456789ab',
  sizeBytes: 80_000_000,
  doneBytes: 0,
  detail: null,
  trial: null,
  versionName: '2026-12-22-0123456789ab',
  byItself: true,
  mayInstall: true,
  tookMillis: null,
};

const noKey: OwnerKeyState = { state: 'missing', publicKey: null, code: null };

const magiskAlone: Partial<WirelessAdbState> = { afterRestart: 'off' };

export const phone = {
  state: settled,
  hubUrl: null as string | null,
  opened: null as OpenedMessage | null,
  openedListeners: new Set<() => void>(),
  shared: [] as SharedContent[],
  sharedListeners: new Set<() => void>(),
  directTargets: [] as (readonly DirectTarget[])[],
  pageOnScreen: null as string | null,
  calls: [] as string[],
  hasSettingsScreens: true,
  screenshots: null as ScreenshotState | null,
  picksFolder: 'on' as 'on' | 'cancelled' | 'other-folder',
  wirelessAdb: null as WirelessAdbState | null,
  canPair: true,
  pairingStarts: 'started' as PairingStart,
  root: (): Promise<RootResult> => Promise.resolve('done'),
  rootFinds: magiskAlone,
  rootCalls: [] as string[],
  rootSetsUp: true,
  launcherAddsWidgets: true,
  takesWidget: true,
  hasBubbles: false,
  bubble: 'opened' as BubbleOutcome,
  bubbleCalls: [] as string[],
  bubbleLock: undefined as number | null | undefined,
  lockIsAsked: false,
  lockListeners: new Set<() => void>(),
  unsentAnswers: [] as readonly UnsentAnswer[],
  places: [] as readonly PhonePlace[],
  folders: {} as Readonly<Record<string, readonly PhoneEntry[]>>,
  nfc: 'missing' as 'missing' | 'off' | 'on',
  sticker: [] as StickerResult[],
  stickerCalls: [] as string[],
  ownerKey: noKey,
  fingerprint: 'signed' as SignedStatement['outcome'],
  signed: [] as OwnerStatement[],
  shells: null as PhoneShells | null,
  tile: null as string | null,
  commandTile: null as string | null,
  tileOutcome: 'there' as TileOutcome,
  offersSending: undefined as boolean | undefined,
  hasSendTile: false,
  takesCopies: true,
  tellsUse: false,
  trustedApps: [] as readonly TrustedApp[],
  tailnet: 'ok' as TailnetState,
  tailnetListeners: new Set<() => void>(),
  uptime: () => Date.now(),
  isInFront: true,
  processStartedAt: 1,
  update: upToDate,
  updateListeners: new Set<(state: AppUpdateState) => void>(),
  updateCalls: [] as string[],
  unfinishedWork: false,
  hasLanguages: false,
  language: null as string | null,
};

export function resetPhone() {
  phone.state = settled;
  phone.hubUrl = null;
  phone.opened = null;
  phone.openedListeners.clear();
  phone.shared = [];
  phone.sharedListeners.clear();
  phone.directTargets = [];
  phone.pageOnScreen = null;
  phone.calls = [];
  phone.hasSettingsScreens = true;
  phone.screenshots = null;
  phone.picksFolder = 'on';
  phone.wirelessAdb = null;
  phone.canPair = true;
  phone.pairingStarts = 'started';
  phone.root = () => Promise.resolve('done');
  phone.rootFinds = magiskAlone;
  phone.rootCalls = [];
  phone.rootSetsUp = true;
  phone.launcherAddsWidgets = true;
  phone.takesWidget = true;
  phone.hasBubbles = false;
  phone.bubble = 'opened';
  phone.bubbleCalls = [];
  phone.bubbleLock = undefined;
  phone.lockIsAsked = false;
  phone.unsentAnswers = [];
  phone.places = [];
  resetFileJobs();
  phone.folders = {};
  phone.nfc = 'missing';
  phone.sticker = [];
  phone.stickerCalls = [];
  phone.ownerKey = noKey;
  phone.fingerprint = 'signed';
  phone.signed = [];
  phone.shells = null;
  phone.tile = null;
  phone.commandTile = null;
  phone.tileOutcome = 'there';
  phone.offersSending = undefined;
  phone.hasSendTile = false;
  phone.takesCopies = true;
  phone.tellsUse = false;
  phone.trustedApps = [];
  phone.tailnet = 'ok';
  phone.tailnetListeners.clear();
  phone.uptime = () => Date.now();
  phone.isInFront = true;
  phone.processStartedAt = 1;
  phone.update = upToDate;
  phone.updateListeners.clear();
  phone.updateCalls = [];
  phone.unfinishedWork = false;
  phone.hasLanguages = false;
  phone.language = null;
}

export function changeUpdate(change: Partial<AppUpdateState>) {
  phone.update = { ...phone.update, ...change };
  for (const listener of phone.updateListeners) listener(phone.update);
}

export function changeTailnet(state: TailnetState) {
  phone.tailnet = state;
  for (const listener of phone.tailnetListeners) listener();
}

function change(next: Partial<ServiceState>) {
  phone.state = { ...phone.state, ...next };
}

function open(name: string): boolean {
  phone.calls.push(name);
  return phone.hasSettingsScreens;
}

async function throughRoot(call: string, next: Partial<ServiceState> = {}): Promise<RootResult> {
  phone.rootCalls.push(call);
  const result = await phone.root();
  if (result === 'done') change(next);
  return result;
}

async function asRoot(call: string, next: Partial<WirelessAdbState> = {}): Promise<RootResult> {
  phone.rootCalls.push(call);
  const result = await phone.root();
  if (result === 'done') {
    phone.wirelessAdb = { ...(phone.wirelessAdb ?? rooted), ...phone.rootFinds, ...next };
  }
  return result;
}

export const tsynapseNative: TsynapseNative = {
  hubAddress: {
    get: () => phone.hubUrl,
    set: (hubUrl) => {
      phone.hubUrl = hubUrl;
    },
  },
  documents: null,
  get shells() {
    return phone.shells;
  },
  share: {
    take: () => Promise.resolve(phone.shared.shift() ?? null),
    onShared: (listener) => {
      phone.sharedListeners.add(listener);
      return () => phone.sharedListeners.delete(listener);
    },
    setTargets: (targets) => {
      phone.directTargets.push(targets);
      return Promise.resolve();
    },
  },
  transfers: null,
  screenshots: {
    read: () => Promise.resolve(phone.screenshots),
    turnOn: (id, name) => {
      phone.calls.push(`screenshots to ${name}`);
      if (phone.picksFolder === 'on') {
        const kept = phone.screenshots ?? { folder: 'DCIM/Screenshots', sent: 0, lastSentAt: null };
        phone.screenshots = { ...kept, computer: { id, name }, obstacle: null };
      }
      return Promise.resolve(phone.picksFolder);
    },
    turnOff: () => {
      phone.screenshots = null;
      return Promise.resolve();
    },
  },
  use: {
    tells: () => phone.tellsUse,
    tell: (enabled) => {
      phone.tellsUse = enabled;
    },
  },
  services: {
    start: () => phone.calls.push('start'),
    processStartedAt: () => phone.processStartedAt,
    readState: () => Promise.resolve(phone.state),
    setConnectionService: (connectionService) => change({ connectionService }),
    setConnectionNotices: (connectionNotices) => change({ connectionNotices }),
    letLargeFilesUseMobileData: (largeFilesOverMobileData) => change({ largeFilesOverMobileData }),
    takeAnswersFromElsewhere: (takesAnswersFromElsewhere) => change({ takesAnswersFromElsewhere }),
    setFetchesFiles: (fetchesFiles) => change({ fetchesFiles }),
    allowNotifications: () => {
      change({ notificationsAllowed: true });
      return Promise.resolve();
    },
    openNotificationSettings: () => open('notification settings'),
    openApprovalSettings: () => open('approval settings'),
    openAtWorkSettings: () => open('at work settings'),
    openMirrorSettings: () => open('mirror settings'),
    openAppInfo: () => open('app info'),
    askForUnrestrictedBattery: () => open('battery question'),
    sendWaiting: () => phone.calls.push('send'),
    keepCodesHere: () => {
      phone.calls.push('keep codes');
      change({ missesOneTimeCodes: false });
    },
  },
  tailscale: {
    readState: () => phone.tailnet,
    onChanged: (listener) => {
      phone.tailnetListeners.add(listener);
      return () => phone.tailnetListeners.delete(listener);
    },
    connectIfOff: () => {
      if (phone.tailnet === 'off') phone.calls.push('connect if off');
    },
    open: () => open('tailscale'),
    connect: () => phone.calls.push('connect'),
    disconnect: () => phone.calls.push('disconnect'),
  },
  look: {
    setColor: (color) => phone.calls.push(`color ${color}`),
    fadeOutPicture: () => Promise.resolve(),
  },
  privacy: {
    hideContentInRecentApps: (hidden) =>
      phone.calls.push(`recent apps ${hidden ? 'hidden' : 'shown'}`),
    isInFront: () => phone.isInFront,
    timeSinceStart: () => phone.uptime(),
  },
  language: {
    isSupported: () => phone.hasLanguages,
    chosen: () => phone.language,
    choose: (language) => {
      phone.language = language;
    },
  },
  push: {
    takeOpened: () => {
      const message = phone.opened;
      phone.opened = null;
      return message;
    },
    onOpened: (listener) => {
      phone.openedListeners.add(listener);
      return () => phone.openedListeners.delete(listener);
    },
    setPageOnScreen: (path) => {
      phone.pageOnScreen = path;
    },
  },
  root: {
    turnOn: () => throughRoot('turn on', { ...setUpWithRoot, root: rootIs('on') }),
    turnOff: async () => {
      const result = await throughRoot('turn off');
      change({ root: rootIs('off') });
      return result;
    },
    sendCodes: (sendsCodes) =>
      throughRoot(`codes ${sendsCodes ? 'on' : 'off'}`, {
        oneTimeCodesHidden: !sendsCodes,
        missesOneTimeCodes: false,
        root: rootIs('on', { sendsCodes }),
      }),
    setUp: (step) => {
      phone.rootCalls.push(`set up ${step}`);
      if (phone.rootSetsUp) change(setUpWithRoot);
      return Promise.resolve(phone.rootSetsUp);
    },
  },
  wirelessAdb: {
    readState: () => Promise.resolve(phone.wirelessAdb),
    askRoot: () => asRoot('look'),
    verify: (port) => asRoot(`verify ${port}`),
    open: (port) => asRoot(`open ${port}`, { access: 'tailnet', keptOpen: true }),
    close: () => asRoot('close', { access: 'closed', keptOpen: false }),
    openDeveloperOptions: () => open('developer options'),
  },
  pairing: {
    isSupported: () => phone.canPair,
    start: ({ nodeId, displayName }) => {
      if (!phone.state.notificationsAllowed) return 'no-notifications';
      phone.calls.push(`pair ${nodeId} ${displayName}`);
      return phone.pairingStarts;
    },
  },
  widgets: {
    canAdd: () => phone.launcherAddsWidgets,
    add: (kind) => {
      phone.calls.push(`add ${kind}`);
      return phone.takesWidget;
    },
  },
  bubbles: {
    isSupported: () => phone.hasBubbles,
    open: (sessionId, title) => {
      phone.bubbleCalls.push(`open ${sessionId} ${title}`);
      return Promise.resolve(phone.bubble);
    },
    remove: (sessionId, withDraft) => {
      phone.bubbleCalls.push(`remove ${sessionId}${withDraft ? ' with its draft' : ''}`);
      return Promise.resolve();
    },
    openSettings: () => open('bubble settings'),
    useLock: (minutes) => {
      phone.bubbleLock = minutes;
    },
    takeLockRequest: () => {
      const isAsked = phone.lockIsAsked;
      phone.lockIsAsked = false;
      return isAsked;
    },
    onLockAsked: (listener) => {
      phone.lockListeners.add(listener);
      return () => phone.lockListeners.delete(listener);
    },
    unsentAnswers: () => Promise.resolve(phone.unsentAnswers),
    takeAnswer: (name, text) => {
      const others = phone.unsentAnswers.filter((one) => one.name !== name || one.text !== text);
      const isThere = others.length < phone.unsentAnswers.length;
      phone.unsentAnswers = others;
      return isThere;
    },
  },
  commandTile: {
    chosen: () => phone.commandTile,
    choose: (jobId, name) => {
      phone.commandTile = jobId;
      phone.calls.push(`tile for ${name}`);
      return Promise.resolve(phone.tileOutcome);
    },
  },
  tiles: {
    chosen: () => phone.tile,
    choose: (computerId, computerName) => {
      phone.tile = computerId;
      phone.calls.push(`tile for ${computerName}`);
      return Promise.resolve(phone.tileOutcome);
    },
  },
  clipboard: {
    offer: (isShared) => {
      phone.offersSending = isShared;
    },
    takesCopies: () => phone.takesCopies,
    takeCopies: (enabled) => {
      phone.takesCopies = enabled;
    },
    trustedApps: () => phone.trustedApps,
    forgetApp: (forgotten) => {
      phone.trustedApps = phone.trustedApps.filter(({ packageName }) => packageName !== forgotten);
    },
    hasTile: () => phone.hasSendTile,
    addTile: () => {
      phone.hasSendTile = phone.tileOutcome === 'there';
      return Promise.resolve(phone.tileOutcome);
    },
  },
  ownerKey: {
    read: () => Promise.resolve(phone.ownerKey),
    create: () => {
      phone.ownerKey = { state: 'there', publicKey: 'a2V5', code: 'e404 bcda b955 e94e aff3' };
      return Promise.resolve(phone.ownerKey);
    },
    sign: (statement) => {
      phone.signed.push(statement);
      const signature = phone.fingerprint === 'signed' ? 'c2lnbmVk' : null;
      return Promise.resolve({ outcome: phone.fingerprint, signature });
    },
  },
  tags: {
    readState: () => phone.nfc,
    write: (code, overwrite) => {
      phone.stickerCalls.push(`write ${code}${overwrite ? ' over it' : ''}`);
      const result = phone.sticker.shift();
      return result ? Promise.resolve(result) : new Promise(() => undefined);
    },
    stop: () => {
      phone.stickerCalls.push('stop');
      return Promise.resolve();
    },
    openSettings: () => open('nfc settings'),
  },
  explorer: {
    places: () => Promise.resolve(phone.places),
    list: ({ path }) => {
      const items = phone.folders[path];
      if (!items) return Promise.reject(new Error('missing'));
      return Promise.resolve({ items, total: items.length, canWrite: true });
    },
    look: (_placeId, path) => {
      const folder = path.slice(0, Math.max(path.lastIndexOf('/'), 0));
      const entry = phone.folders[folder]?.find(({ name }) => path.endsWith(name));
      if (!entry) return Promise.reject(new Error('missing'));
      return Promise.resolve({ ...entry, folder: `/storage/${folder}`, canWrite: true });
    },
    addressOf: (placeId, path) => Promise.resolve(`file:///${placeId}/${path}`),
    thumbnail: () => Promise.resolve(null),
    ...changesOfFiles,
    openAllFilesAccess: () => open('all files'),
  },
  updates: {
    read: () => Promise.resolve(phone.update),
    onChanged: (listener) => {
      phone.updateListeners.add(listener);
      return () => phone.updateListeners.delete(listener);
    },
    look: () => phone.updateCalls.push('look'),
    installNow: () => phone.updateCalls.push('install'),
    later: () => {
      phone.updateCalls.push('later');
      changeUpdate({ step: 'put-off' });
    },
    setByItself: (byItself) => {
      phone.update = { ...phone.update, byItself };
    },
    setUnfinishedWork: (unfinished) => {
      phone.unfinishedWork = unfinished;
    },
    pageFailed: () => phone.updateCalls.push('page failed'),
    appFailed: () => phone.updateCalls.push('app failed'),
    openInstallPermission: () => open('install permission'),
  },
};
