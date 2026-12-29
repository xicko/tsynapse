import type { Api } from '@tsynapse/api';
import { Directory, File, Paths } from 'expo-file-system';
import type { UploadOptions } from 'tsynapse-native';

import { storage } from '@/storage/storage';

import { chooseFiles, chooseFolder } from '../on-device/sources';
import { sendFiles } from '../send-files';
import { aDocument, calls, fakePhone } from '../testing/fake-native-transfers';
import type { EngineOptions } from './engine';
import { describeGroup } from './group-text';
import { goesStraight } from '../send-to';
import { createNativeEngine } from './native-engine';
import { savedTransfers, saveTransfer } from './saved-transfers';
import type { DownloadRecord, UploadRecord } from './transfer';
import { describePace, describeTransfer } from './transfer-text';

jest.mock('tsynapse-native', () => jest.requireActual<object>('../testing/fake-native-transfers'));
jest.mock('../on-device/sources', () =>
  jest.requireActual<object>('../on-device/sources.android.ts'),
);

const hubUrl = 'http://hub.test:7420';
const told = { onUploaded: jest.fn(), onDownloaded: jest.fn(), onTooLateToCancel: jest.fn() };
const options: EngineOptions = { api: {} as Api, hubUrl, ...told };

const settle = () => new Promise<void>((resolve) => setImmediate(resolve));

function start() {
  const engine = createNativeEngine(options);
  engine.start();
  return engine;
}

async function pickOne() {
  const [file] = await chooseFiles({ multiple: false });
  if (!file) throw new Error('No file was chosen.');
  return file;
}

beforeEach(() => {
  storage.clearAll();
  fakePhone.reset();
});

test('shows what the phone moves for this hub', () => {
  fakePhone.shows({ id: 'a' }, { id: 'b', hubUrl: 'http://other.test' });
  const engine = start();
  const ids = () => engine.store.getState().transfers.map(({ record }) => record.id);
  expect(ids()).toEqual(['a']);
  fakePhone.shows({ id: 'a' }, { id: 'c' });
  expect(ids()).toEqual(['a', 'c']);
  engine.stop();
  expect(fakePhone.listeners()).toBe(0);
});

test('starting twice listens once', () => {
  const engine = start();
  engine.start();
  expect(fakePhone.listeners()).toBe(2);
});

test('says how fast a file moves and how long it still takes', () => {
  const engine = start();
  fakePhone.shows({
    phase: 'moving',
    sizeBytes: 1_000 * 1000 ** 2,
    phaseBytes: 400 * 1000 ** 2,
    doneBytes: 384 * 1000 ** 2,
    bytesPerSecond: 5 * 1000 ** 2,
  });
  const [transfer] = engine.store.getState().transfers;
  expect(transfer && describeTransfer(transfer, 0)).toBe('Uploading, 400 MB of 1 GB');
  expect(transfer && describePace(transfer, 0)).toBe('5 MB/s, 2 min left');
});

test.each([
  ['upload', 'file-changed', 'choose', 'This file was changed or deleted since you chose it.'],
  ['upload', 'gone', 'restart', 'The hub no longer has this upload.'],
  ['upload', 'mismatch', 'restart', 'What arrived is not the same as the file'],
  ['upload', 'hub-full', 'continue', 'The hub has no space for this file.'],
  ['upload', 'unreadable', 'continue', 'This file cannot be read right now.'],
  ['upload', 'refused', 'continue', 'Not on Sundays.'],
  ['download', 'gone', 'none', 'This file is no longer on the hub.'],
  ['download', 'damaged', 'restart', 'What arrived is damaged'],
  ['download', 'phone-full', 'continue', 'This phone has no space for the file.'],
  ['download', 'sender-gone', 'continue', 'The device that sends it is offline.'],
] as const)('explains why an %s stopped: %s', (kind, problem, remedy, text) => {
  const engine = start();
  fakePhone.shows({ kind, problem, phase: 'stopped', detail: 'Not on Sundays.' });
  const phase = engine.store.getState().transfers[0]?.phase;
  expect(phase).toMatchObject({ name: 'stopped', remedy });
  expect(phase?.name === 'stopped' && phase.problem).toContain(text);
});

test.each([
  [{ phase: 'waiting-for-wifi' }, 'Waits for Wi-Fi, 380 MB of 1.46 GB'],
  [{ phase: 'paused' }, 'Paused, 380 MB of 1.46 GB.'],
  [
    { phase: 'paused', problem: 'app-stopped' },
    'Paused, 380 MB of 1.46 GB, because you stopped the app.',
  ],
] as const)('says why a transfer does not move: %j', (change, text) => {
  const engine = start();
  fakePhone.shows({ sizeBytes: 1.46 * 1000 ** 3, doneBytes: 380 * 1000 ** 2, ...change });
  const [transfer] = engine.store.getState().transfers;
  expect(transfer && describeTransfer(transfer, 0)).toBe(text);
});

test('asks for the same file again', () => {
  const engine = start();
  fakePhone.shows({ phase: 'needs-file', problem: 'another-file', doneBytes: 500 });
  const [transfer] = engine.store.getState().transfers;
  expect(transfer && describeTransfer(transfer, 0)).toBe(
    'That is a different file. Choose the same file again to continue from 500 B.',
  );
});

test('a chosen file goes straight to a phone only when this one hands files out', async () => {
  const pixel = { id: 'phone-1', name: 'Pixel', way: 'hub', connected: true } as const;
  expect(goesStraight({ ...pixel, fetchesStraight: true }, [await pickOne()])).toBe(false);
  calls.handsOutFiles.mockReturnValueOnce(true);
  const files = [await pickOne()];
  expect(goesStraight({ ...pixel, fetchesStraight: true }, files)).toBe(true);
  expect(goesStraight(pixel, files)).toBe(false);
});

test('hands a chosen file to the phone', async () => {
  const engine = start();
  await engine.upload(await pickOne(), 3_600, { id: 'computer-1', name: 'Desk' });
  expect(calls.upload).toHaveBeenCalledWith(expect.stringMatching(/^upload-/), aDocument, {
    keepSeconds: 3_600,
    recipientId: 'computer-1',
    recipientName: 'Desk',
    toPhone: false,
    folder: null,
    group: null,
    key: null,
  });
  await engine.choose('upload-1', await pickOne());
  expect(calls.choose).toHaveBeenCalledWith('upload-1', aDocument);
  (await pickOne()).discard();
  expect(calls.putDown).toHaveBeenCalledWith(aDocument.uri);
});

test('gives the phone the key that the computer waits for', async () => {
  const desk = { id: 'computer-1', name: 'Desk' };
  await start().upload(await pickOne(), 3_600, desk, { key: 'request-0001' });
  expect(calls.upload).toHaveBeenLastCalledWith(
    expect.any(String),
    aDocument,
    expect.objectContaining({ key: 'request-0001', group: null }),
  );
});

test('says that a phone is one, and what became of a file that took the hub', async () => {
  const engine = start();
  await engine.upload(await pickOne(), undefined, { id: 'phone-1', name: 'Pixel', way: 'hub' });
  expect(calls.upload).toHaveBeenCalledWith(expect.any(String), aDocument, {
    keepSeconds: null,
    recipientId: 'phone-1',
    recipientName: 'Pixel',
    toPhone: true,
    folder: null,
    group: null,
    key: null,
  });
  const arrived = {
    phase: 'finished',
    way: 'hub',
    recipientId: 'a',
    recipientName: 'Pixel',
  } as const;
  fakePhone.shows(arrived, { ...arrived, triedDirectly: true });
  expect(
    engine.store.getState().transfers.map((transfer) => describeTransfer(transfer, 0)),
  ).toEqual([
    'On the hub. Pixel takes it from there.',
    'On the hub, because Pixel could not be reached directly. Pixel takes it from there.',
  ]);
});

test.each([
  ['ERR_NO_ROOM', 'This device has no room for the file.'],
  ['ERR_FILE_NOT_READABLE', 'The file cannot be read any more.'],
])('says why a file was not taken: %s', async (code, message) => {
  const engine = start();
  const file = await pickOne();
  fakePhone.fails(code);
  await expect(engine.upload(file)).rejects.toThrow(message);
});

test('passes the other requests on', async () => {
  const engine = start();
  const file = { name: 'a/b.txt', mediaType: 'text/plain', sizeBytes: 1, sha256: 'x' };
  engine.download([{ id: '7', ...file }]);
  const asked = { ...file, fileId: '7', fileName: 'a_b.txt', recipientId: null, folder: null };
  expect(calls.download).toHaveBeenCalledWith([asked], null);
  engine.pause('a');
  engine.resume('b');
  engine.takeTheHub('c');
  await engine.cancel('d', 'more');
  engine.allowMobileData?.('e');
  engine.wake();
  const { pause, resume, takeTheHub, cancel, allowMobileData } = calls;
  const requests = [pause, resume, takeTheHub, cancel, allowMobileData];
  expect(requests.map((call) => call.mock.calls)).toEqual(
    [['a'], ['b'], ['c'], ['d', 'more'], ['e']].map((ids) => [[ids]]),
  );
  expect(calls.wake).toHaveBeenCalledTimes(1);
});

test('tells how a transfer ended', () => {
  start();
  fakePhone.ends({ outcome: 'sent', recipientName: 'Desk', way: 'direct' });
  fakePhone.ends({ outcome: 'downloaded', name: 'a.txt' });
  fakePhone.ends({ outcome: 'too-late', name: 'b.txt' });
  fakePhone.ends({ outcome: 'stopped' });
  fakePhone.ends({ outcome: 'downloaded', hubUrl: 'http://other.test' });
  expect(told.onUploaded.mock.calls).toEqual([
    [{ name: 'holiday.mp4', recipientName: 'Desk', way: 'direct' }],
  ]);
  expect(told.onDownloaded.mock.calls).toEqual([['a.txt']]);
  expect(told.onTooLateToCancel.mock.calls).toEqual([['b.txt']]);
});

describe('what is sent together', () => {
  const trip = { key: 'trip-0001', name: 'Trip', count: 3, sizeBytes: 3_000, fromFolder: true };
  const coming = { ...trip, count: 40, sizeBytes: null, fromFolder: false };

  const textOf = (engine: ReturnType<typeof start>) => {
    const { transfers } = engine.store.getState();
    const group = transfers[0]?.record.group;
    return group && describeGroup(group, transfers);
  };

  test('goes to the phone with its group and the folder inside it', async () => {
    const engine = start();
    calls.pickFolder.mockResolvedValue({
      count: 2,
      files: ['Trip', 'Trip/sea'].map((folder) => ({ ...aDocument, folder })),
    });
    const { files } = (await chooseFolder?.()) ?? { files: [] };
    await sendFiles(engine, files, { keepSeconds: undefined, recipient: undefined });
    expect(calls.pickFolder).toHaveBeenCalledWith(500, 10_000);
    const sent = calls.upload.mock.calls as unknown as [string, unknown, UploadOptions][];
    expect(sent.map(([, , { folder }]) => folder)).toEqual([null, 'sea']);
    const [first, second] = sent.map(([, , { group }]) => group);
    expect(first).toMatchObject({ name: 'Trip', count: 2, sizeBytes: 2_000, fromFolder: true });
    expect(second).toEqual(first);
  });

  test('a folder with too much or nothing in it says so', async () => {
    calls.pickFolder.mockResolvedValueOnce({ count: 1_234, files: [] });
    expect((await chooseFolder?.())?.problem).toMatch(/these are 1,234\./);
    calls.pickFolder.mockResolvedValueOnce({ count: 0, files: [] });
    expect((await chooseFolder?.())?.problem).toBe('There is no file in this folder.');
    calls.pickFolder.mockResolvedValueOnce(null);
    expect(await chooseFolder?.()).toEqual({ files: [] });
  });

  test('is one entry with the bytes of all its files', () => {
    const engine = start();
    fakePhone.shows(
      { id: 'b', group: trip, phase: 'moving', phaseBytes: 500, bytesPerSecond: 100 },
      { id: 'c', group: trip },
    );
    expect(textOf(engine)).toBe('Uploading, 1 of 3 files, 1.5 KB of 3 KB');
  });

  test('counts what comes by itself, also when not all of it is known yet', () => {
    const engine = start();
    const file = { kind: 'download', group: coming, recipientId: 'phone-1' } as const;
    const saved = { phase: 'finished', doneBytes: 1_000, savedUri: 'content://media/1' } as const;
    fakePhone.shows(
      { ...file, ...saved, id: 'a', savedIn: 'Download/tsynapse/Trip/maps' },
      { ...file, ...saved, id: 'b', savedIn: 'Pictures/tsynapse' },
      { ...file, id: 'c', phase: 'moving', phaseBytes: 500 },
    );
    expect(textOf(engine)).toBe('Downloading, 2 of 40 files, 2.5 KB of 3 KB');
    fakePhone.shows({ ...file, id: 'c', phase: 'moving', phaseBytes: 500, way: 'direct' });
    expect(textOf(engine)).toMatch(/^Downloading straight from the sender, /);
    fakePhone.shows(
      { ...file, ...saved, id: 'a', savedIn: 'Download/tsynapse/Trip/maps' },
      { ...file, ...saved, id: 'b', savedIn: 'Pictures/tsynapse' },
    );
    expect(textOf(engine)).toBe(
      '2 of 40 files saved in Download/tsynapse/Trip and Pictures/tsynapse',
    );
  });

  test('tells its end once, with its name', () => {
    start();
    fakePhone.ends({ outcome: 'sent', name: 'c.jpg', group: trip });
    expect(told.onUploaded.mock.calls).toEqual([[{ name: 'Trip', count: 3 }]]);
  });
});

describe('what the version before had begun', () => {
  const upload: UploadRecord = {
    id: 'upload-early',
    kind: 'upload',
    hubUrl,
    name: 'early.mp4',
    sizeBytes: 9,
    doneBytes: 3,
    startedAt: 1,
    paused: false,
    uploadId: 'on-hub',
    sha256: 'abc',
  };
  const download: DownloadRecord = {
    id: 'download-7',
    kind: 'download',
    hubUrl,
    name: 'a.txt',
    sizeBytes: 5,
    doneBytes: 2,
    startedAt: 2,
    paused: true,
    fileId: '7',
    mediaType: 'text/plain',
    sha256: 'def',
    finished: false,
  };

  test('goes on with the file it had copied or kept', async () => {
    const copies = new Directory(Paths.cache, 'uploads');
    copies.create({ intermediates: true, idempotent: true });
    new File(copies, 'upload-early').writeSync('123456789');
    saveTransfer(upload);
    saveTransfer({ ...upload, id: 'kept', startedAt: 2 });
    storage.set(
      'chosen-file/kept',
      JSON.stringify({ uri: 'content://a', sizeBytes: 9, modifiedAt: 4 }),
    );
    saveTransfer({ ...upload, id: 'lost', startedAt: 3 });
    saveTransfer({ ...upload, id: 'thrown-away', startedAt: 4, cancelled: true });
    saveTransfer({ ...download, startedAt: 5 });
    start();
    await settle();
    const [earlier] = calls.takeOver.mock.calls[0] ?? [];
    expect(earlier).toMatchObject([
      { id: 'upload-early', state: 'runnable', uploadId: 'on-hub', sourceSizeBytes: 9 },
      { id: 'kept', state: 'runnable', sourceUri: 'content://a', sourceModifiedAt: 4 },
      { id: 'lost', state: 'needs-file', doneBytes: 3 },
      { id: 'thrown-away', state: 'cancelled' },
      { id: 'download-7', state: 'paused', fileName: 'a.txt', fileId: '7' },
    ]);
    expect(earlier?.[0]?.sourceUri).toMatch(/uploads\/upload-early$/);
    expect(savedTransfers()).toEqual([]);
    expect(storage.getAllKeys()).toEqual([]);
  });

  test('stays until the phone has it', async () => {
    saveTransfer(upload);
    fakePhone.fails('ERR_DATABASE');
    start();
    await settle();
    expect(savedTransfers()).toHaveLength(1);
  });
});
