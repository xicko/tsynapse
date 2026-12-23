export type HubAddressStore = {
  readonly get: () => string | null;
  readonly set: (hubUrl: string) => void;
};

export type LeftOut = {
  readonly appName: string;
  readonly count: number;
  readonly firstAt: number;
  readonly lastAt: number;
};

export type ServiceState = {
  readonly notificationsAllowed: boolean;
  readonly mirrorAllowed: boolean;
  readonly batteryUnrestricted: boolean;
  readonly tailscaleInstalled: boolean;
  readonly pushSetUp: boolean;
  readonly connectionService: boolean;
  readonly connectionNotices: boolean;
  readonly waitingNotifications: number;
  readonly waitingSince: number | null;
  readonly leftOut: readonly LeftOut[];
  readonly oneTimeCodesHidden: boolean;
  readonly rootCanShowCodes: boolean;
  readonly packageName: string;
};

export type CodesResult = 'done' | 'refused' | 'no-answer' | 'failed';

export type OpenedMessage = {
  readonly category: string;
  readonly approvalId?: string;
  readonly deviceId?: string;
  readonly fileId?: string;
  readonly jobId?: string;
  readonly noteId?: string;
  readonly notificationId?: string;
  readonly sessionId?: string;
};

export type BackgroundServices = {
  readonly start: () => void;
  readonly readState: () => Promise<ServiceState>;
  readonly setConnectionService: (enabled: boolean) => void;
  readonly setConnectionNotices: (enabled: boolean) => void;
  readonly allowNotifications: () => Promise<void>;
  readonly openNotificationSettings: () => boolean;
  readonly openMirrorSettings: () => boolean;
  readonly openAppInfo: () => boolean;
  readonly askForUnrestrictedBattery: () => boolean;
  readonly sendWaiting: () => void;
  readonly showOneTimeCodes: () => Promise<CodesResult>;
};

export type Tailscale = {
  readonly open: () => boolean;
  readonly connect: () => void;
  readonly disconnect: () => void;
};

export type PushMessages = {
  readonly takeOpened: () => OpenedMessage | null;
  readonly onOpened: (listener: () => void) => () => void;
};

export type WirelessAdbState = {
  readonly port: number;
  readonly access: 'closed' | 'tailnet' | 'everywhere';
  readonly afterRestart: 'unknown' | 'unavailable' | 'off' | 'on' | 'outdated';
  readonly otherModule: boolean;
};

export type RootResult =
  | 'done'
  | 'refused'
  | 'no-answer'
  | 'no-tailnet'
  | 'unprotected'
  | 'debugging-off'
  | 'not-limited'
  | 'not-listening'
  | 'still-open'
  | 'other-port'
  | 'port-taken'
  | 'no-magisk'
  | 'other-module'
  | 'wrong-module'
  | 'not-installed'
  | 'failed';

export type WirelessAdb = {
  readonly readState: () => Promise<WirelessAdbState | null>;
  readonly askRoot: () => Promise<RootResult>;
  readonly verify: (port: number) => Promise<RootResult>;
  readonly open: (port: number) => Promise<RootResult>;
  readonly close: () => Promise<RootResult>;
  readonly keepAfterRestart: (port: number) => Promise<RootResult>;
  readonly forgetAfterRestart: () => Promise<RootResult>;
  readonly openDeveloperOptions: () => boolean;
};

export type KeptDocument = {
  readonly uri: string;
  readonly sizeBytes: number;
  readonly modifiedAt: number | null;
};

export type PickedDocument = KeptDocument & {
  readonly name: string;
  readonly mediaType: string | null;
  readonly lasts: boolean;
};

export type OpenDocument = {
  readonly read: (offset: number, length: number) => Promise<Uint8Array<ArrayBuffer>>;
  readonly close: () => void;
};

export type Documents = {
  readonly pick: (multiple: boolean) => Promise<readonly PickedDocument[]>;
  readonly open: (document: KeptDocument) => OpenDocument;
  readonly copy: (uri: string, target: string) => Promise<void>;
  readonly giveBack: (uri: string) => void;
  readonly giveBackAllBut: (uris: readonly string[]) => void;
};

export type WidgetKind = 'devices' | 'requests';

export type HomeWidgets = {
  readonly canAdd: () => boolean;
  readonly add: (kind: WidgetKind) => boolean;
};

export type TsynapseNative = {
  readonly hubAddress: HubAddressStore | null;
  readonly services: BackgroundServices | null;
  readonly tailscale: Tailscale | null;
  readonly push: PushMessages | null;
  readonly wirelessAdb: WirelessAdb | null;
  readonly documents: Documents | null;
  readonly widgets: HomeWidgets | null;
};
