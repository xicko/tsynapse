import type { OpenedMessage, ServiceState, TsynapseNative } from 'tsynapse-native';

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

export const phone = {
  state: settled,
  hubUrl: null as string | null,
  opened: null as OpenedMessage | null,
  openedListeners: new Set<() => void>(),
  calls: [] as string[],
  hasSettingsScreens: true,
};

export function resetPhone() {
  phone.state = settled;
  phone.hubUrl = null;
  phone.opened = null;
  phone.openedListeners.clear();
  phone.calls = [];
  phone.hasSettingsScreens = true;
}

function change(next: Partial<ServiceState>) {
  phone.state = { ...phone.state, ...next };
}

function open(name: string): boolean {
  phone.calls.push(name);
  return phone.hasSettingsScreens;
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
};
