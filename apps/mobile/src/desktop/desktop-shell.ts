import type { ColorName } from '@tsynapse/ui';
import type { OpenedMessage } from 'tsynapse-native';

import type { ThemeChoice } from '@/theme/theme-store';

export type Errand = string | OpenedMessage;

export type ProgramStatus =
  | { readonly state: 'off' }
  | { readonly state: 'starting' }
  | {
      readonly state: 'linked';
      readonly device: string;
      readonly capabilities: readonly string[];
    }
  | { readonly state: 'unlinked'; readonly reason: string }
  | { readonly state: 'elsewhere'; readonly holder: string; readonly hub: string }
  | { readonly state: 'stopped'; readonly reason: string; readonly retrySeconds: number };

export type NodeReport = {
  readonly status: ProgramStatus;
  readonly missing: readonly { readonly capability: string; readonly reason: string }[];
};

export type DesktopUpdate =
  | { readonly step: 'unknown' | 'nothing-newer' }
  | { readonly step: 'hub-away'; readonly reason: string }
  | { readonly step: 'on-hub' | 'put-off' | 'installing'; readonly release: string }
  | { readonly step: 'downloading'; readonly release: string; readonly percent: number }
  | { readonly step: 'ready' | 'failed'; readonly release: string; readonly reason: string };

export type KeptText = {
  readonly id: string;
  readonly kind: string;
  readonly since: number;
};

export type PanelPart = 'now' | 'copied';

export type PanelOpening = { readonly part: PanelPart; readonly times: number };

export type PanelChoices = {
  readonly nowShortcut: string | null;
  readonly shortcut: string | null;
};

export type TakenText = {
  readonly text: string;
  readonly secondsLeft: number | null;
};

export type ShellLanguage = 'en' | 'mn';

export type DesktopPackage = {
  readonly os: string;
  readonly arch: string;
  readonly bundle: string;
};

export type DesktopState = {
  readonly hub: string | null;
  readonly hubDevice: string | null;
  readonly theme: ThemeChoice;
  readonly color: ColorName;
  readonly sizePercent: number;
  readonly language: ShellLanguage;
  readonly node: boolean;
  readonly wake?: boolean;
  readonly adb?: boolean;
  readonly power?: boolean;
  readonly terminal: boolean;
  readonly agent: boolean;
  readonly agentFolders: readonly string[];
  readonly folders?: boolean;
  readonly explorer?: boolean;
  readonly receiveFolder: string | null;
  readonly mirror: boolean;
  readonly camera?: boolean;
  readonly cameraProblem?: string | null;
  readonly stayAwake: boolean;
  readonly tray: boolean;
  readonly notifications: boolean;
  readonly clipboard: boolean;
  readonly clipboardProblem: string | null;
  readonly kept: KeptText | null;
  readonly panel: PanelChoices;
  readonly ignoresNextCopy: boolean;
  readonly shortcutProblems: Readonly<Record<PanelPart, string | null>>;
  readonly panelOpening: PanelOpening;
  readonly paste: boolean;
  readonly canPaste: boolean;
  readonly pastesNow: boolean;
  readonly requestsWaiting: number;
  readonly nodeReport: NodeReport;
  readonly newsStatus: ProgramStatus;
  readonly startAtLogin: boolean;
  readonly updates: boolean;
  readonly system: string;
  readonly screens: readonly string[];
  readonly version: string;
  readonly release: string | null;
  readonly package?: DesktopPackage | null;
  readonly updateByItself: boolean;
  readonly update: DesktopUpdate;
};

export type FileToSend = {
  readonly id: number;
  readonly name: string;
  readonly folder: string | null;
  readonly mediaType: string | null;
  readonly sizeBytes: number;
};

export type FilesToSend = {
  readonly files: readonly FileToSend[];
  readonly count: number;
  readonly unread: string | null;
};

export type KindOfChoice = 'file' | 'files' | 'folder';

export type FileWish = {
  readonly id: string;
  readonly request: string;
  readonly name: string;
  readonly recipientId: string;
  readonly keepSeconds?: number | undefined;
  readonly folder?: string | undefined;
  readonly group?: { readonly key: string; readonly name: string; readonly count: number };
};

export type DeliveryProgress = {
  readonly step: 'reading' | 'direct' | 'hub';
  readonly doneBytes: number;
  readonly uploadId: string | null;
};

export type DeliveredWay = 'direct' | 'hub' | 'earlier';

export type FetchOrder = {
  readonly id: string;
  readonly request: string;
  readonly fileId: string;
  readonly name: string;
  readonly sizeBytes: number;
  readonly sha256: string;
  readonly folder?: string | undefined;
  readonly group?:
    { readonly key: string; readonly name: string; readonly count: number } | undefined;
};

export type FetchEnd = 'fetched' | 'gone' | 'damaged' | 'full' | 'shut' | 'away';

export type FoundHub = {
  readonly name: string;
  readonly address: string;
};

export type DesktopShell = {
  readonly watch: (onState: (state: DesktopState) => void) => Promise<void>;
  readonly listen: (onErrand: (errand: Errand) => void) => Promise<void>;
  readonly findHubs: () => Promise<readonly FoundHub[]>;
  readonly setHub: (address: string | null, others: readonly string[]) => Promise<void>;
  readonly setTheme: (theme: ThemeChoice) => Promise<void>;
  readonly setColor: (color: ColorName) => Promise<void>;
  readonly setSize: (percent: number) => Promise<void>;
  readonly setLanguage: (language: ShellLanguage) => Promise<void>;
  readonly setNode: (on: boolean) => Promise<void>;
  readonly setWake: (on: boolean) => Promise<void>;
  readonly setAdb: (on: boolean) => Promise<void>;
  readonly setPower: (on: boolean) => Promise<void>;
  readonly setTerminal: (on: boolean) => Promise<void>;
  readonly setAgent: (on: boolean) => Promise<void>;
  readonly setFolders: (on: boolean) => Promise<void>;
  readonly setExplorer: (on: boolean) => Promise<void>;
  readonly setMirror: (on: boolean) => Promise<void>;
  readonly setCamera: (on: boolean) => Promise<void>;
  readonly setStayAwake: (on: boolean) => Promise<void>;
  readonly addAgentFolder: () => Promise<void>;
  readonly removeAgentFolder: (folder: string) => Promise<void>;
  readonly setReceive: (on: boolean) => Promise<void>;
  readonly openReceiveFolder: () => Promise<void>;
  readonly openScreen: (system: string, address: string) => Promise<void>;
  readonly openSession: (session: string) => Promise<void>;
  readonly setStartAtLogin: (on: boolean) => Promise<void>;
  readonly setTray: (on: boolean) => Promise<void>;
  readonly setNotifications: (on: boolean) => Promise<void>;
  readonly setClipboard: (on: boolean) => Promise<void>;
  readonly sendKept: (id: string) => Promise<void>;
  readonly takeText: (taken: TakenText) => Promise<void>;
  readonly takePicture: (picture: ArrayBuffer) => Promise<void>;
  readonly takeFilesToSend: (most: number, mostCounted: number) => Promise<FilesToSend | null>;
  readonly chooseFilesToSend: (
    kind: KindOfChoice,
    most: number,
    mostCounted: number,
  ) => Promise<FilesToSend | null>;
  readonly beginCopy: (sizeBytes: number) => Promise<number | null>;
  readonly addToCopy: (id: number, piece: ArrayBuffer) => Promise<void>;
  readonly deliverFile: (
    file: number,
    wish: FileWish,
    onProgress: (progress: DeliveryProgress) => void,
  ) => Promise<DeliveredWay>;
  readonly stopDelivery: (id: string) => Promise<void>;
  readonly fetchFile: (
    order: FetchOrder,
    onProgress: (progress: DeliveryProgress) => void,
  ) => Promise<FetchEnd>;
  readonly forgetDownload: (id: string, request: string) => Promise<void>;
  readonly tellDownload: (name: string) => Promise<void>;
  readonly readFileToSend: (id: number, start: number, end: number) => Promise<ArrayBuffer>;
  readonly forgetFilesToSend: (ids: readonly number[]) => Promise<void>;
  readonly ignoreNextCopy: (on: boolean) => Promise<void>;
  readonly hidePanel: () => Promise<void>;
  readonly openFromPanel: (errand: Errand) => Promise<void>;
  readonly setPanelShortcut: (part: PanelPart, keys: string | null) => Promise<void>;
  readonly setPaste: (on: boolean) => Promise<void>;
  readonly setUpdateByItself: (on: boolean) => Promise<void>;
  readonly checkForUpdate: () => Promise<void>;
  readonly installUpdate: () => Promise<void>;
  readonly putOffUpdate: () => Promise<void>;
};
