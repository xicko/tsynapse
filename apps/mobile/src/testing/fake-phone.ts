import type {
  AppUpdateState,
  CodesResult,
  OpenedMessage,
  RootResult,
  ServiceState,
  DirectTarget,
  SharedContent,
  TailnetState,
  TsynapseNative,
  WirelessAdbState,
} from 'tsynapse-native';

const settled: ServiceState = {
  notificationsAllowed: true,
  approvalsPassDoNotDisturb: false,
  mirrorAllowed: true,
  batteryUnrestricted: true,
  tailscaleInstalled: true,
  pushSetUp: true,
  lastMessageAt: null,
  connectionService: true,
  connectionNotices: true,
  largeFilesOverMobileData: false,
  savesIntoFolders: true,
  fetchesFiles: true,
  waitingNotifications: 0,
  waitingSince: null,
  leftOut: [],
  oneTimeCodesHidden: false,
  rootCanShowCodes: false,
  packageName: 'com.example.tsynapse',
};

export const rooted: WirelessAdbState = {
  port: 5555,
  access: 'closed',
  afterRestart: 'unknown',
  otherModule: false,
};

const upToDate: AppUpdateState = {
  step: 'current',
  release: '2026-12-22-0123456789ab',
  sizeBytes: 80_000_000,
  doneBytes: 0,
  detail: null,
  versionName: '2026-12-22-0123456789ab',
  byItself: true,
  mayInstall: true,
};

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
  wirelessAdb: null as WirelessAdbState | null,
  root: (): Promise<RootResult> => Promise.resolve('done'),
  rootFinds: magiskAlone,
  rootCalls: [] as string[],
  codes: (): Promise<CodesResult> => Promise.resolve('done'),
  launcherAddsWidgets: true,
  takesWidget: true,
  tailnet: 'ok' as TailnetState,
  tailnetListeners: new Set<() => void>(),
  uptime: () => Date.now(),
  update: upToDate,
  updateListeners: new Set<(state: AppUpdateState) => void>(),
  updateCalls: [] as string[],
  unfinishedWork: false,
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
  phone.wirelessAdb = null;
  phone.root = () => Promise.resolve('done');
  phone.rootFinds = magiskAlone;
  phone.rootCalls = [];
  phone.codes = () => Promise.resolve('done');
  phone.launcherAddsWidgets = true;
  phone.takesWidget = true;
  phone.tailnet = 'ok';
  phone.tailnetListeners.clear();
  phone.uptime = () => Date.now();
  phone.update = upToDate;
  phone.updateListeners.clear();
  phone.updateCalls = [];
  phone.unfinishedWork = false;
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
  services: {
    start: () => phone.calls.push('start'),
    readState: () => Promise.resolve(phone.state),
    setConnectionService: (connectionService) => change({ connectionService }),
    setConnectionNotices: (connectionNotices) => change({ connectionNotices }),
    letLargeFilesUseMobileData: (largeFilesOverMobileData) => change({ largeFilesOverMobileData }),
    setFetchesFiles: (fetchesFiles) => change({ fetchesFiles }),
    allowNotifications: () => {
      change({ notificationsAllowed: true });
      return Promise.resolve();
    },
    openNotificationSettings: () => open('notification settings'),
    openApprovalSettings: () => open('approval settings'),
    openMirrorSettings: () => open('mirror settings'),
    openAppInfo: () => open('app info'),
    askForUnrestrictedBattery: () => open('battery question'),
    sendWaiting: () => phone.calls.push('send'),
    showOneTimeCodes: async () => {
      phone.rootCalls.push('show codes');
      const result = await phone.codes();
      if (result === 'done') change({ oneTimeCodesHidden: false });
      return result;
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
  privacy: {
    hideContentInRecentApps: (hidden) =>
      phone.calls.push(`recent apps ${hidden ? 'hidden' : 'shown'}`),
    timeSinceStart: () => phone.uptime(),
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
  wirelessAdb: {
    readState: () => Promise.resolve(phone.wirelessAdb),
    askRoot: () => asRoot('look'),
    verify: (port) => asRoot(`verify ${port}`),
    open: (port) => asRoot(`open ${port}`, { access: 'tailnet' }),
    close: () => asRoot('close', { access: 'closed' }),
    keepAfterRestart: (port) => asRoot(`keep ${port}`, { afterRestart: 'on' }),
    forgetAfterRestart: () => asRoot('forget', { afterRestart: 'off' }),
    openDeveloperOptions: () => open('developer options'),
  },
  widgets: {
    canAdd: () => phone.launcherAddsWidgets,
    add: (kind) => {
      phone.calls.push(`add ${kind}`);
      return phone.takesWidget;
    },
  },
  updates: {
    read: () => Promise.resolve(phone.update),
    onChanged: (listener) => {
      phone.updateListeners.add(listener);
      return () => phone.updateListeners.delete(listener);
    },
    look: () => phone.updateCalls.push('look'),
    installNow: () => phone.updateCalls.push('install'),
    setByItself: (byItself) => {
      phone.update = { ...phone.update, byItself };
    },
    setUnfinishedWork: (unfinished) => {
      phone.unfinishedWork = unfinished;
    },
    openInstallPermission: () => open('install permission'),
  },
};
