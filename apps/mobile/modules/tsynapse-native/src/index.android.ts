import { requireNativeModule, type NativeModule } from 'expo';

import type { OpenedMessage, ServiceState, TsynapseNative } from './types';

export type * from './types';

declare class AndroidModule extends NativeModule<{ onMessageOpened: () => void }> {
  getHubUrl(): string | null;
  setHubUrl(hubUrl: string): void;
  start(): void;
  getState(): Promise<ServiceState>;
  setConnectionService(enabled: boolean): void;
  setConnectionNotices(enabled: boolean): void;
  askForNotifications(): Promise<{ readonly granted: boolean; readonly canAskAgain: boolean }>;
  openNotificationSettings(): boolean;
  openMirrorSettings(): boolean;
  openAppInfo(): boolean;
  askForUnrestrictedBattery(): boolean;
  openTailscale(): boolean;
  connectTailscale(): void;
  disconnectTailscale(): void;
  takeOpenedMessage(): OpenedMessage | null;
}

const android = requireNativeModule<AndroidModule>('TsynapseNative');

async function allowNotifications(): Promise<void> {
  const { granted, canAskAgain } = await android.askForNotifications();
  if (!granted && !canAskAgain) android.openNotificationSettings();
}

export const tsynapseNative: TsynapseNative = {
  hubAddress: {
    get: () => android.getHubUrl(),
    set: (hubUrl) => android.setHubUrl(hubUrl),
  },
  services: {
    start: () => android.start(),
    readState: () => android.getState(),
    setConnectionService: (enabled) => android.setConnectionService(enabled),
    setConnectionNotices: (enabled) => android.setConnectionNotices(enabled),
    allowNotifications,
    openNotificationSettings: () => android.openNotificationSettings(),
    openMirrorSettings: () => android.openMirrorSettings(),
    openAppInfo: () => android.openAppInfo(),
    askForUnrestrictedBattery: () => android.askForUnrestrictedBattery(),
  },
  tailscale: {
    open: () => android.openTailscale(),
    connect: () => android.connectTailscale(),
    disconnect: () => android.disconnectTailscale(),
  },
  push: {
    takeOpened: () => android.takeOpenedMessage(),
    onOpened: (listener) => {
      const subscription = android.addListener('onMessageOpened', listener);
      return () => subscription.remove();
    },
  },
};
