export type HubAddressStore = {
  readonly get: () => string | null;
  readonly set: (hubUrl: string) => void;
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
};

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

export type TsynapseNative = {
  readonly hubAddress: HubAddressStore | null;
  readonly services: BackgroundServices | null;
  readonly tailscale: Tailscale | null;
  readonly push: PushMessages | null;
};
