import type {
  OpenedMessage,
  RootResult,
  ServiceState,
  TsynapseNative,
  WirelessAdbState,
} from 'tsynapse-native';

const settled: ServiceState = {
  notificationsAllowed: true,
  mirrorAllowed: true,
  batteryUnrestricted: true,
  tailscaleInstalled: true,
  pushSetUp: true,
  connectionService: true,
  connectionNotices: true,
  waitingNotifications: 0,
};

export const rooted: WirelessAdbState = {
  port: 5555,
  access: 'closed',
  afterRestart: 'unknown',
  otherModule: false,
};

const magiskAlone: Partial<WirelessAdbState> = { afterRestart: 'off' };

export const phone = {
  state: settled,
  hubUrl: null as string | null,
  opened: null as OpenedMessage | null,
  openedListeners: new Set<() => void>(),
  calls: [] as string[],
  hasSettingsScreens: true,
  wirelessAdb: null as WirelessAdbState | null,
  root: (): Promise<RootResult> => Promise.resolve('done'),
  rootFinds: magiskAlone,
  rootCalls: [] as string[],
};

export function resetPhone() {
  phone.state = settled;
  phone.hubUrl = null;
  phone.opened = null;
  phone.openedListeners.clear();
  phone.calls = [];
  phone.hasSettingsScreens = true;
  phone.wirelessAdb = null;
  phone.root = () => Promise.resolve('done');
  phone.rootFinds = magiskAlone;
  phone.rootCalls = [];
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
  services: {
    start: () => phone.calls.push('start'),
    readState: () => Promise.resolve(phone.state),
    setConnectionService: (connectionService) => change({ connectionService }),
    setConnectionNotices: (connectionNotices) => change({ connectionNotices }),
    allowNotifications: () => {
      change({ notificationsAllowed: true });
      return Promise.resolve();
    },
    openNotificationSettings: () => open('notification settings'),
    openMirrorSettings: () => open('mirror settings'),
    openAppInfo: () => open('app info'),
    askForUnrestrictedBattery: () => open('battery question'),
  },
  tailscale: {
    open: () => open('tailscale'),
    connect: () => phone.calls.push('connect'),
    disconnect: () => phone.calls.push('disconnect'),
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
};
