import { requireNativeModule, type NativeModule } from 'expo';

import type {
  CodesResult,
  Documents,
  OpenDocument,
  OpenedMessage,
  RootResult,
  ServiceState,
  TsynapseNative,
  WidgetKind,
  WirelessAdbState,
} from './types';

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
  sendWaiting(): void;
  showOneTimeCodes(): Promise<CodesResult>;
  openTailscale(): boolean;
  connectTailscale(): void;
  disconnectTailscale(): void;
  takeOpenedMessage(): OpenedMessage | null;
  readWirelessAdb(): Promise<WirelessAdbState | null>;
  askRootAboutAdb(): Promise<RootResult>;
  verifyAdbPort(port: number): Promise<RootResult>;
  openAdbPort(port: number): Promise<RootResult>;
  closeAdbPort(): Promise<RootResult>;
  keepAdbPort(port: number): Promise<RootResult>;
  forgetAdbPort(): Promise<RootResult>;
  openDeveloperOptions(): boolean;
  canAddWidgets(): boolean;
  addWidget(kind: WidgetKind): boolean;
}

declare class DocumentsModule extends NativeModule {
  readonly OpenDocument: new (
    uri: string,
    sizeBytes: number,
    modifiedAt: number | null,
  ) => OpenDocument;
  pick: Documents['pick'];
  copy: Documents['copy'];
  giveBack: Documents['giveBack'];
  giveBackAllBut: Documents['giveBackAllBut'];
}

const android = requireNativeModule<AndroidModule>('TsynapseNative');
const documents = requireNativeModule<DocumentsModule>('TsynapseDocuments');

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
    sendWaiting: () => android.sendWaiting(),
    showOneTimeCodes: () => android.showOneTimeCodes(),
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
  wirelessAdb: {
    readState: () => android.readWirelessAdb(),
    askRoot: () => android.askRootAboutAdb(),
    verify: (port) => android.verifyAdbPort(port),
    open: (port) => android.openAdbPort(port),
    close: () => android.closeAdbPort(),
    keepAfterRestart: (port) => android.keepAdbPort(port),
    forgetAfterRestart: () => android.forgetAdbPort(),
    openDeveloperOptions: () => android.openDeveloperOptions(),
  },
  documents: {
    pick: (multiple) => documents.pick(multiple),
    open: ({ uri, sizeBytes, modifiedAt }) =>
      new documents.OpenDocument(uri, sizeBytes, modifiedAt),
    copy: (uri, target) => documents.copy(uri, target),
    giveBack: (uri) => documents.giveBack(uri),
    giveBackAllBut: (uris) => documents.giveBackAllBut(uris),
  },
  widgets: {
    canAdd: () => android.canAddWidgets(),
    add: (kind) => android.addWidget(kind),
  },
};
