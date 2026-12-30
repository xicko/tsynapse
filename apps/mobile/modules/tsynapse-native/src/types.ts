import type { PhoneExplorer } from './explorer';
import type { OwnerKey } from './owner-key';
import type { Aloud } from './aloud';
import type { PhoneShells } from './phone-shells';

export type * from './explorer';

export type HubAddressStore = {
  readonly get: () => string | null;
  readonly set: (hubUrl: string, before?: string) => void;
};

export type LeftOut = {
  readonly appName: string;
  readonly count: number;
  readonly firstAt: number;
  readonly lastAt: number;
};

export type ServiceState = {
  readonly notificationsAllowed: boolean;
  readonly approvalsPassDoNotDisturb: boolean | null;
  readonly codesPassDoNotDisturb: boolean | null;
  readonly showsAgentsAtWork: boolean;
  readonly mirrorAllowed: boolean;
  readonly batteryUnrestricted: boolean;
  readonly tailscaleInstalled: boolean;
  readonly pushSetUp: boolean;
  readonly lastMessageAt: number | null;
  readonly connectionService: boolean;
  readonly connectionNotices: boolean;
  readonly largeFilesOverMobileData: boolean;
  readonly takesAnswersFromElsewhere: boolean;
  readonly savesIntoFolders: boolean;
  readonly fetchesFiles: boolean;
  readonly waitingNotifications: number;
  readonly waitingSince: number | null;
  readonly leftOut: readonly LeftOut[];
  readonly oneTimeCodesHidden: boolean;
  readonly missesOneTimeCodes: boolean;
  readonly packageName: string;
  readonly root: RootState | null;
};

export type RootStep =
  | 'access'
  | 'messages'
  | 'battery'
  | 'background-data'
  | 'codes'
  | 'updates'
  | 'unused'
  | 'tailscale';

export type RootDeed = {
  readonly deed:
    | RootStep
    | 'listener-bound'
    | 'app-installed'
    | 'adb-opened'
    | 'adb-closed'
    | 'module-installed'
    | 'bubbles-allowed'
    | 'tailscale-started'
    | 'shell-opened';
  readonly at: number;
  readonly detail: string | null;
};

export type RootState = {
  readonly use: 'off' | 'on' | 'refused' | 'gone';
  readonly sendsCodes: boolean | null;
  readonly leftAlone: readonly RootStep[];
  readonly failed: readonly RootStep[];
  readonly done: readonly RootDeed[];
};

export type OpenedMessage = {
  readonly category: string;
  readonly approvalId?: string;
  readonly chatWith?: string;
  readonly deviceId?: string;
  readonly fileId?: string;
  readonly folder?: string;
  readonly groupId?: string;
  readonly jobId?: string;
  readonly ruleId?: string;
  readonly noteId?: string;
  readonly notificationId?: string;
  readonly projectId?: string;
  readonly pullRequest?: string;
  readonly sessionId?: string;
  readonly shows?: string;
  readonly tmux?: string;
};

export type BackgroundServices = {
  readonly start: () => void;
  readonly processStartedAt: () => number;
  readonly readState: () => Promise<ServiceState>;
  readonly setConnectionService: (enabled: boolean) => void;
  readonly setConnectionNotices: (enabled: boolean) => void;
  readonly letLargeFilesUseMobileData: (enabled: boolean) => void;
  readonly takeAnswersFromElsewhere: (enabled: boolean) => void;
  readonly setFetchesFiles: (enabled: boolean) => void;
  readonly allowNotifications: () => Promise<void>;
  readonly openNotificationSettings: () => boolean;
  readonly openApprovalSettings: () => boolean;
  readonly openCodeSettings: () => boolean;
  readonly openAtWorkSettings: () => boolean;
  readonly openKindSettings: (appId: string, channelId: string) => boolean;
  readonly openMirrorSettings: () => boolean;
  readonly openAppInfo: () => boolean;
  readonly askForUnrestrictedBattery: () => boolean;
  readonly sendWaiting: () => void;
  readonly keepCodesHere: () => void;
};

export type PhoneUse = {
  readonly tells: () => boolean;
  readonly tell: (enabled: boolean) => void;
};

export type TailnetState = 'ok' | 'off' | 'off-without-app';

export type Tailscale = {
  readonly readState: () => TailnetState;
  readonly onChanged: (listener: () => void) => () => void;
  readonly connectIfOff: () => void;
  readonly open: () => boolean;
  readonly connect: () => void;
  readonly disconnect: () => void;
};

export type AppLook = {
  readonly setColor: (color: string) => void;
  readonly fadeOutPicture: () => Promise<void>;
};

export type AppPrivacy = {
  readonly hideContentInRecentApps: (hidden: boolean) => void;
  readonly isInFront: () => boolean;
  readonly timeSinceStart: () => number;
};

export type PhoneLanguage = {
  readonly isSupported: () => boolean;
  readonly chosen: () => string | null;
  readonly choose: (language: string | null) => void;
};

export type PushMessages = {
  readonly takeOpened: () => OpenedMessage | null;
  readonly onOpened: (listener: () => void) => () => void;
  readonly setPageOnScreen: (path: string | null) => void;
};

export type WirelessAdbState = {
  readonly port: number;
  readonly access: 'closed' | 'tailnet' | 'everywhere';
  readonly afterRestart: 'unknown' | 'unavailable' | 'off' | 'on' | 'outdated';
  readonly otherModule: boolean;
  readonly keptOpen: boolean;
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

export type PhoneRoot = {
  readonly turnOn: () => Promise<RootResult>;
  readonly turnOff: () => Promise<RootResult>;
  readonly sendCodes: (enabled: boolean) => Promise<RootResult>;
  readonly setUp: (step: RootStep) => Promise<boolean>;
};

export type WirelessAdb = {
  readonly readState: () => Promise<WirelessAdbState | null>;
  readonly askRoot: () => Promise<RootResult>;
  readonly verify: (port: number) => Promise<RootResult>;
  readonly open: (port: number) => Promise<RootResult>;
  readonly close: () => Promise<RootResult>;
  readonly openDeveloperOptions: () => boolean;
};

export type PairingStart = 'started' | 'no-notifications' | 'no-settings';

export type ComputerToPair = { readonly nodeId: string; readonly displayName: string };

export type PhonePairing = {
  readonly isSupported: () => boolean;
  readonly start: (computer: ComputerToPair) => PairingStart;
  readonly openSettings: () => boolean;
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

export type PickedFolder = {
  readonly files: readonly (PickedDocument & { readonly folder: string })[];
  readonly count: number;
};

export type Documents = {
  readonly pick: (multiple: boolean) => Promise<readonly PickedDocument[]>;
  readonly pickFolder: (mostFiles: number, mostCounted: number) => Promise<PickedFolder | null>;
  readonly putDown: (uri: string) => Promise<void>;
};

export type DirectTarget = {
  readonly id: string;
  readonly name: string;
  readonly isPhone: boolean;
};

export type SharedContent = {
  readonly files: readonly PickedDocument[];
  readonly leftOut: number;
  readonly title: string | null;
  readonly text: string | null;
  readonly isCut: boolean;
  readonly target: DirectTarget | null;
};

export type ShareTarget = {
  readonly take: () => Promise<SharedContent | null>;
  readonly onShared: (listener: () => void) => () => void;
  readonly setTargets: (targets: readonly DirectTarget[]) => Promise<void>;
};

export type TransferProblem =
  | 'another-file'
  | 'file-changed'
  | 'gone'
  | 'group-gone'
  | 'mismatch'
  | 'damaged'
  | 'hub-full'
  | 'phone-full'
  | 'unreadable'
  | 'refused'
  | 'app-stopped'
  | 'sender-gone';

export type GroupOfFiles = {
  readonly key: string;
  readonly name: string;
  readonly count: number;
  readonly sizeBytes: number | null;
  readonly fromFolder: boolean;
};

type KnownTransfer = {
  readonly id: string;
  readonly kind: 'upload' | 'download';
  readonly hubUrl: string;
  readonly name: string;
  readonly mediaType: string | null;
  readonly sizeBytes: number;
  readonly doneBytes: number;
  readonly startedAt: number;
  readonly sha256: string | null;
  readonly problem: TransferProblem | null;
  readonly detail: string | null;
  readonly recipientId: string | null;
  readonly recipientName: string | null;
  readonly way: 'direct' | 'hub' | null;
  readonly triedDirectly: boolean;
  readonly discardedAt: string | null;
  readonly fileId: string | null;
  readonly savedUri: string | null;
  readonly savedIn: string | null;
  readonly group: GroupOfFiles | null;
  readonly folder: string | null;
};

export type NativeTransfer = KnownTransfer & {
  readonly phase:
    | 'queued'
    | 'checking'
    | 'connecting'
    | 'moving'
    | 'waiting'
    | 'waiting-for-wifi'
    | 'paused'
    | 'needs-file'
    | 'stopped'
    | 'finished';
  readonly phaseBytes: number;
  readonly bytesPerSecond: number | null;
};

export type EndedTransfer = KnownTransfer & {
  readonly outcome: 'sent' | 'downloaded' | 'too-late' | 'stopped' | 'dropped';
};

export type EarlierTransfer = Pick<
  KnownTransfer,
  'id' | 'kind' | 'hubUrl' | 'name' | 'sizeBytes' | 'doneBytes' | 'startedAt'
> & {
  readonly state: 'runnable' | 'paused' | 'needs-file' | 'finished' | 'cancelled';
  readonly mediaType?: string | undefined;
  readonly sha256?: string | undefined;
  readonly sourceUri?: string | undefined;
  readonly sourceSizeBytes?: number | undefined;
  readonly sourceModifiedAt?: number | null | undefined;
  readonly keepSeconds?: number | undefined;
  readonly recipientId?: string | undefined;
  readonly recipientName?: string | undefined;
  readonly uploadId?: string | undefined;
  readonly idempotencyKey?: string | undefined;
  readonly directKey?: string | undefined;
  readonly way?: 'direct' | 'hub' | undefined;
  readonly discardedAt?: string | undefined;
  readonly unchecked?: boolean | undefined;
  readonly fileId?: string | undefined;
  readonly fileName?: string | undefined;
};

export type FileOnHub = {
  readonly fileId: string;
  readonly name: string;
  readonly fileName: string;
  readonly mediaType: string;
  readonly sizeBytes: number;
  readonly sha256: string;
  readonly recipientId: string | null;
  readonly folder: string | null;
};

export type UploadOptions = {
  readonly keepSeconds: number | null;
  readonly recipientId: string | null;
  readonly recipientName: string | null;
  readonly toPhone: boolean;
  readonly folder: string | null;
  readonly group: GroupOfFiles | null;
  readonly key: string | null;
};

export type ScreenshotObstacle = {
  readonly reason:
    | 'no-access'
    | 'hub-away'
    | 'hub-too-old'
    | 'computer-away'
    | 'computer-gone'
    | 'computer-too-old'
    | 'computer-refuses'
    | 'wifi';
  readonly waiting: number;
  readonly detail: string | null;
};

export type ScreenshotState = {
  readonly folder: string;
  readonly computer: { readonly id: string; readonly name: string };
  readonly sent: number;
  readonly lastSentAt: number | null;
  readonly obstacle: ScreenshotObstacle | null;
};

export type Screenshots = {
  readonly read: () => Promise<ScreenshotState | null>;
  readonly turnOn: (
    computerId: string,
    computerName: string,
  ) => Promise<'on' | 'cancelled' | 'other-folder'>;
  readonly turnOff: () => Promise<void>;
};

export type NativeTransfers = {
  readonly list: () => readonly NativeTransfer[];
  readonly onChanged: (listener: (transfers: readonly NativeTransfer[]) => void) => () => void;
  readonly onEnded: (listener: (transfer: EndedTransfer) => void) => () => void;
  readonly takeOver: (earlier: readonly EarlierTransfer[]) => Promise<void>;
  readonly wake: () => void;
  readonly handsOutFiles: () => boolean;
  readonly upload: (id: string, file: PickedDocument, options: UploadOptions) => Promise<void>;
  readonly download: (files: readonly FileOnHub[], group: GroupOfFiles | null) => Promise<void>;
  readonly choose: (id: string, file: PickedDocument) => Promise<void>;
  readonly pause: (ids: readonly string[]) => Promise<void>;
  readonly resume: (ids: readonly string[]) => Promise<void>;
  readonly takeTheHub: (ids: readonly string[]) => Promise<void>;
  readonly allowMobileData: (ids: readonly string[]) => Promise<void>;
  readonly open: (id: string) => Promise<void>;
  readonly openAddress: (address: string, mediaType: string, name: string) => Promise<void>;
  readonly share: (id: string) => Promise<void>;
  readonly cancel: (ids: readonly string[]) => Promise<void>;
};

export type WidgetKind = 'devices' | 'agents' | 'requests' | 'commands';

export type HomeWidgets = {
  readonly canAdd: () => boolean;
  readonly add: (kind: WidgetKind) => boolean;
};

export type BubbleOutcome = 'opened' | 'bubbles-off' | 'messages-off' | 'not-shown';

export type UnsentAnswer = {
  readonly name: string;
  readonly text: string;
  readonly key: string | null;
  readonly sessionId?: string;
  readonly chatWith?: string | null;
};

export type SessionBubbles = {
  readonly isSupported: () => boolean;
  readonly open: (sessionId: string, title: string) => Promise<BubbleOutcome>;
  readonly remove: (sessionId: string, withDraft: boolean) => Promise<void>;
  readonly openSettings: () => boolean;
  readonly useLock: (minutes: number | null) => void;
  readonly takeLockRequest: () => boolean;
  readonly onLockAsked: (listener: () => void) => () => void;
  readonly unsentAnswers: () => Promise<readonly UnsentAnswer[]>;
  readonly takeAnswer: (name: string, text: string) => boolean;
};

export type StickerResult =
  'done' | 'holds-tag' | 'holds-other' | 'read-only' | 'too-small' | 'unusable' | 'moved';

export type NfcTags = {
  readonly readState: () => 'missing' | 'off' | 'on';
  readonly write: (code: string, overwrite: boolean) => Promise<StickerResult | null>;
  readonly stop: () => Promise<void>;
  readonly openSettings: () => boolean;
};

export type TileOutcome = 'there' | 'not-added' | 'by-hand';

export type WakeTiles = {
  readonly chosen: () => string | null;
  readonly choose: (computerId: string, computerName: string) => Promise<TileOutcome>;
};

export type CommandTile = {
  readonly chosen: () => string | null;
  readonly choose: (jobId: string, name: string) => Promise<TileOutcome>;
};

export type TrustedApp = { readonly packageName: string; readonly name: string };

export type PhoneClipboard = {
  readonly offer: (isShared: boolean) => void;
  readonly takesCopies: () => boolean;
  readonly takeCopies: (enabled: boolean) => void;
  readonly trustedApps: () => readonly TrustedApp[];
  readonly forgetApp: (packageName: string) => void;
  readonly hasTile: () => boolean;
  readonly addTile: () => Promise<TileOutcome>;
};

export type AppUpdateStep =
  | 'unknown'
  | 'hub-away'
  | 'not-offered'
  | 'current'
  | 'test-build'
  | 'other-key'
  | 'switched-off'
  | 'put-off'
  | 'waits-for-trial'
  | 'waits-for-wifi'
  | 'downloading'
  | 'waits-for-rest'
  | 'installing'
  | 'confirm'
  | 'phone-full'
  | 'damaged'
  | 'untrusted'
  | 'refused';

export type AppUpdateTrial = {
  readonly state: string;
  readonly triedBy: string | null;
  readonly onScreenSeconds: number;
  readonly neededSeconds: number;
};

export type AppUpdateState = {
  readonly step: AppUpdateStep;
  readonly release: string | null;
  readonly sizeBytes: number | null;
  readonly doneBytes: number;
  readonly detail: string | null;
  readonly versionName: string;
  readonly byItself: boolean;
  readonly mayInstall: boolean;
  readonly tookMillis: number | null;
  readonly trial: AppUpdateTrial | null;
};

export type AppUpdates = {
  readonly read: () => Promise<AppUpdateState>;
  readonly onChanged: (listener: (state: AppUpdateState) => void) => () => void;
  readonly look: () => void;
  readonly installNow: () => void;
  readonly later: () => void;
  readonly setByItself: (enabled: boolean) => void;
  readonly setUnfinishedWork: (unfinished: boolean) => void;
  readonly pageFailed: () => void;
  readonly appFailed: () => void;
  readonly openInstallPermission: () => boolean;
};

export type TsynapseNative = {
  readonly hubAddress: HubAddressStore | null;
  readonly services: BackgroundServices | null;
  readonly use: PhoneUse | null;
  readonly tailscale: Tailscale | null;
  readonly look: AppLook | null;
  readonly privacy: AppPrivacy | null;
  readonly language: PhoneLanguage | null;
  readonly push: PushMessages | null;
  readonly root: PhoneRoot | null;
  readonly shells: PhoneShells | null;
  readonly wirelessAdb: WirelessAdb | null;
  readonly pairing: PhonePairing | null;
  readonly documents: Documents | null;
  readonly share: ShareTarget | null;
  readonly transfers: NativeTransfers | null;
  readonly screenshots: Screenshots | null;
  readonly widgets: HomeWidgets | null;
  readonly bubbles: SessionBubbles | null;
  readonly tags: NfcTags | null;
  readonly ownerKey: OwnerKey | null;
  readonly tiles: WakeTiles | null;
  readonly commandTile: CommandTile | null;
  readonly clipboard: PhoneClipboard | null;
  readonly updates: AppUpdates | null;
  readonly explorer: PhoneExplorer | null;
  readonly aloud: Aloud | null;
};
