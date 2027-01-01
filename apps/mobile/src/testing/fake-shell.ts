import { act } from '@testing-library/react-native';

import type {
  DeliveredWay,
  DeliveryProgress,
  DesktopShell,
  DesktopState,
  Errand,
  FetchEnd,
  FetchOrder,
  FilesToSend,
  FileWish,
  KindOfChoice,
  PanelPart,
  ShellLanguage,
  TakenText,
} from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';

import initialState from './desktop-state.json';

type Listener = (state: DesktopState) => void;
type Answering =
  | 'watch'
  | 'listen'
  | 'findHubs'
  | 'takeFilesToSend'
  | 'chooseFilesToSend'
  | 'beginCopy'
  | 'deliverFile'
  | 'fetchFile'
  | 'readFileToSend';
type ActionName = Exclude<keyof DesktopShell, Answering>;

const firstState = initialState as DesktopState;
let state = firstState;
let listener: Listener | undefined;
let shell: DesktopShell | undefined;
let sendErrand: ((errand: Errand) => void) | undefined;

function show(change: Partial<DesktopState>): Promise<void> {
  state = { ...state, ...change };
  listener?.(state);
  return Promise.resolve();
}

function createShell(): jest.Mocked<DesktopShell> {
  return {
    watch: jest.fn((onState: Listener) => {
      listener = onState;
      return show({});
    }),
    listen: jest.fn((errand: (errand: Errand) => void) => {
      sendErrand = errand;
      return Promise.resolve();
    }),
    findHubs: jest.fn(() => Promise.resolve([])),
    setHub: jest.fn((hub: string | null, _others: readonly string[]) => show({ hub })),
    setTheme: jest.fn((theme: DesktopState['theme']) => show({ theme })),
    setColor: jest.fn((color: DesktopState['color']) => show({ color })),
    setSize: jest.fn((sizePercent: number) => show({ sizePercent })),
    setLanguage: jest.fn((language: ShellLanguage) => show({ language })),
    setNode: jest.fn((node: boolean) => show({ node })),
    setWake: jest.fn((wake: boolean) => show({ wake })),
    setAdb: jest.fn((adb: boolean) => show({ adb })),
    setPower: jest.fn((power: boolean) => show({ power })),
    setTerminal: jest.fn((terminal: boolean) => show({ terminal })),
    setAgent: jest.fn((agent: boolean) => show({ agent })),
    setFolders: jest.fn((folders: boolean) => show({ folders })),
    setExplorer: jest.fn((explorer: boolean) => show({ explorer })),
    setMirror: jest.fn((mirror: boolean) => show({ mirror })),
    setCamera: jest.fn((camera: boolean) => show({ camera })),
    setStayAwake: jest.fn((stayAwake: boolean) => show({ stayAwake })),
    addAgentFolder: jest.fn(() => show({ agentFolders: [...state.agentFolders, '/work/new'] })),
    removeAgentFolder: jest.fn((folder: string) =>
      show({ agentFolders: state.agentFolders.filter((known) => known !== folder) }),
    ),
    setReceive: jest.fn((on: boolean) => show({ receiveFolder: on ? '/work/received' : null })),
    openReceiveFolder: jest.fn(() => Promise.resolve()),
    openScreen: jest.fn((_system: string, _address: string) => Promise.resolve()),
    openSession: jest.fn((_session: string) => Promise.resolve()),
    setStartAtLogin: jest.fn((startAtLogin: boolean) => show({ startAtLogin })),
    setTray: jest.fn((tray: boolean) => show({ tray })),
    setNotifications: jest.fn((notifications: boolean) => show({ notifications })),
    setClipboard: jest.fn((clipboard: boolean) => show({ clipboard })),
    sendKept: jest.fn((_id: string) => show({ kept: null })),
    takeText: jest.fn((_taken: TakenText) => Promise.resolve()),
    takePicture: jest.fn((_picture: ArrayBuffer) => Promise.resolve()),
    takeFilesToSend: jest.fn((_most: number, _mostCounted: number) =>
      Promise.resolve<FilesToSend | null>(null),
    ),
    chooseFilesToSend: jest.fn((_kind: KindOfChoice, _most: number, _mostCounted: number) =>
      Promise.resolve<FilesToSend | null>(null),
    ),
    beginCopy: jest.fn((_sizeBytes: number) => Promise.resolve<number | null>(1)),
    addToCopy: jest.fn((_id: number, _piece: ArrayBuffer) => Promise.resolve()),
    deliverFile: jest.fn(
      (_file: number, _wish: FileWish, _onProgress: (progress: DeliveryProgress) => void) =>
        Promise.resolve<DeliveredWay>('direct'),
    ),
    stopDelivery: jest.fn((_id: string) => Promise.resolve()),
    fetchFile: jest.fn((_order: FetchOrder, _onProgress: (progress: DeliveryProgress) => void) =>
      Promise.resolve<FetchEnd>('fetched'),
    ),
    forgetDownload: jest.fn((_id: string, _request: string) => Promise.resolve()),
    tellDownload: jest.fn((_name: string) => Promise.resolve()),
    readFileToSend: jest.fn((_id: number, _start: number, _end: number) =>
      Promise.resolve(new ArrayBuffer(0)),
    ),
    forgetFilesToSend: jest.fn((_ids: readonly number[]) => Promise.resolve()),
    ignoreNextCopy: jest.fn((ignoresNextCopy: boolean) => show({ ignoresNextCopy })),
    hidePanel: jest.fn(() => Promise.resolve()),
    openFromPanel: jest.fn((_errand: Errand) => Promise.resolve()),
    setPanelShortcut: jest.fn((part: PanelPart, keys: string | null) =>
      show({ panel: { ...state.panel, [part === 'now' ? 'nowShortcut' : 'shortcut']: keys } }),
    ),
    setPaste: jest.fn((paste: boolean) => show({ paste })),
    setUpdateByItself: jest.fn((updateByItself: boolean) => show({ updateByItself })),
    checkForUpdate: jest.fn(() => Promise.resolve()),
    installUpdate: jest.fn(() => Promise.resolve()),
    putOffUpdate: jest.fn(() => {
      const release = 'release' in state.update ? state.update.release : '';
      return show({ update: { step: 'put-off', release } });
    }),
  };
}

export function findShell(): DesktopShell | undefined {
  return shell;
}

export function installFakeShell() {
  let current = createShell();

  beforeEach(() => {
    current = createShell();
    shell = current;
    state = firstState;
    listener = undefined;
    useDesktopStore.setState({ state: undefined });
  });

  return {
    get calls() {
      return current;
    },
    leave: () => {
      shell = undefined;
    },
    send: (errand: Errand) =>
      act(async () => {
        sendErrand?.(errand);
        await Promise.resolve();
      }),
    show: (change: Partial<DesktopState>) =>
      act(async () => {
        await show(change);
        useDesktopStore.setState({ state });
      }),
    refuse: (name: ActionName, message: string) =>
      current[name].mockImplementation(() => Promise.reject(new Error(message))),
  };
}
