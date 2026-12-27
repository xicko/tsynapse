import type {
  EarlierTransfer,
  EndedTransfer,
  NativeTransfer,
  NativeTransfers,
  PickedDocument,
  PickedFolder,
} from 'tsynapse-native';

const aTransfer: NativeTransfer = {
  id: 'upload-1',
  kind: 'upload',
  hubUrl: 'http://hub.test:7420',
  name: 'holiday.mp4',
  mediaType: 'video/mp4',
  sizeBytes: 1_000,
  doneBytes: 0,
  startedAt: 1,
  sha256: null,
  problem: null,
  detail: null,
  recipientId: null,
  recipientName: null,
  way: null,
  triedDirectly: false,
  discardedAt: null,
  fileId: null,
  savedUri: null,
  savedIn: null,
  group: null,
  folder: null,
  phase: 'queued',
  phaseBytes: 0,
  bytesPerSecond: null,
};

export const aDocument: PickedDocument = {
  uri: 'content://provider.test/document/1',
  name: 'holiday.mp4',
  mediaType: 'video/mp4',
  sizeBytes: 1_000,
  modifiedAt: 5,
  lasts: true,
};

const changeListeners = new Set<(transfers: readonly NativeTransfer[]) => void>();
const endListeners = new Set<(transfer: EndedTransfer) => void>();
let shown: readonly NativeTransfer[] = [];
let failure: Error | undefined;

function listen<Listener>(listeners: Set<Listener>, listener: Listener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

const answer = () => (failure ? Promise.reject(failure) : Promise.resolve());

export const calls = {
  takeOver: jest.fn((_earlier: readonly EarlierTransfer[]) => answer()),
  wake: jest.fn(),
  handsOutFiles: jest.fn(() => false),
  upload: jest.fn(answer),
  download: jest.fn(answer),
  choose: jest.fn(answer),
  pause: jest.fn(answer),
  resume: jest.fn(answer),
  takeTheHub: jest.fn(answer),
  allowMobileData: jest.fn(answer),
  open: jest.fn(answer),
  openAddress: jest.fn(answer),
  share: jest.fn(answer),
  cancel: jest.fn(answer),
  putDown: jest.fn(answer),
  pickFolder: jest.fn((_most: number) => Promise.resolve<PickedFolder | null>(null)),
};

const transfers: NativeTransfers = {
  ...calls,
  list: () => shown,
  onChanged: (listener) => listen(changeListeners, listener),
  onEnded: (listener) => listen(endListeners, listener),
};

export const fakePhone = {
  reset: () => {
    shown = [];
    failure = undefined;
    changeListeners.clear();
    endListeners.clear();
    jest.clearAllMocks();
  },
  fails: (code: string) => {
    failure = Object.assign(new Error(code), { code });
  },
  shows: (...changes: readonly Partial<NativeTransfer>[]) => {
    shown = changes.map((change) => ({ ...aTransfer, ...change }));
    for (const listener of changeListeners) listener(shown);
  },
  ends: (change: Partial<EndedTransfer> & Pick<EndedTransfer, 'outcome'>) => {
    for (const listener of endListeners) listener({ ...aTransfer, ...change });
  },
  listeners: () => changeListeners.size + endListeners.size,
};

export const tsynapseNative = {
  documents: {
    pick: () => Promise.resolve([aDocument]),
    pickFolder: calls.pickFolder,
    putDown: calls.putDown,
  },
  transfers,
};
