import { installFakeHub, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { sendFiles } from '../send-files';
import { contentOf } from '../testing/content';
import {
  localDownloads,
  resetFileSystem,
  settle,
  startEngine,
  stopEngines,
  until,
} from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import { pickFile } from '../testing/fake-picker';
import type { TransferEngine } from './engine';
import { describeGroup, describeProblems } from './group-text';
import { groupsOf, progressOf } from './grouped-transfers';
import { savedTransfers } from './saved-transfers';

jest.mock('expo-document-picker', () => jest.requireActual<object>('../testing/fake-picker'));
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
});

afterEach(() => {
  stopEngines();
  jest.useRealTimers();
});

const folders = ['Trip', 'Trip', 'Trip/day one', 'Trip/day two'] as const;

async function sendTrip(start = startEngine(hub)) {
  const trip = await Promise.all(
    folders.map(async (folder, place) => ({
      ...(await pickFile(`${place}.jpg`, contentOf(1_000))),
      folder,
    })),
  );
  await sendFiles(start.engine, trip, { keepSeconds: 60, recipient: undefined });
  return start;
}

const isEmpty = (engine: TransferEngine) => () => engine.store.getState().transfers.length === 0;
const wanted = () => [...files.uploads.values()].map((upload) => upload.wanted);

function onlyGroup(engine: TransferEngine) {
  const [entry, other] = groupsOf(engine.store.getState().transfers);
  if (!entry?.group || other) throw new Error('that is not one group');
  return { group: entry.group, transfers: entry.transfers };
}

const textOf = (engine: TransferEngine) => {
  const { group, transfers } = onlyGroup(engine);
  return describeGroup(group, transfers);
};

test('every file says to which group it belongs, and the end is told once', async () => {
  const { engine, told } = await sendTrip();
  await until(isEmpty(engine));
  const [first] = wanted();
  expect(first?.group).toMatchObject({ name: 'Trip', count: 4 });
  expect(new Set(wanted().map(({ group }) => group?.key)).size).toBe(1);
  expect(wanted().map(({ group }) => group?.folder)).toEqual([
    undefined,
    undefined,
    'day one',
    'day two',
  ]);
  expect(told.uploaded).toHaveBeenCalledTimes(1);
  expect(told.uploaded).toHaveBeenCalledWith(expect.objectContaining({ name: 'Trip', count: 4 }));
});

test('an older hub gets the files without the group', async () => {
  files.beforeCreate = ({ body }) =>
    typeof body === 'object' && body !== null && 'group' in body
      ? problem(422, { errors: [{ location: 'body.group', message: 'unexpected property' }] })
      : undefined;
  const { engine } = await sendTrip();
  await until(isEmpty(engine));
  expect(wanted().map(({ name }) => name)).toEqual(['0.jpg', '1.jpg', '2.jpg', '3.jpg']);
});

test('one file with a problem does not hold up the others, and goes on when asked', async () => {
  files.beforeAppend = ({ path }) => (path.endsWith('/upload-2') ? problem(507) : undefined);
  const { engine, told } = await sendTrip();
  await until(() => engine.store.getState().transfers.length === 1);
  const { group, transfers } = onlyGroup(engine);
  expect(progressOf(group, transfers)).toEqual({ files: 3, doneBytes: 3_000 });
  expect(textOf(engine)).toBe('3 of 4 files sent.');
  expect(describeProblems(transfers)).toBe('1 file needs your help');
  expect(told.uploaded).not.toHaveBeenCalled();
  files.beforeAppend = () => undefined;
  engine.resume(...transfers.map(({ record }) => record.id));
  await until(isEmpty(engine));
  expect(told.uploaded).toHaveBeenCalledTimes(1);
});

test('stops and goes on as one, also after the app was away', async () => {
  const gate = createGate();
  files.beforeAppend = async ({ path }) => {
    if (!path.endsWith('/upload-1')) await gate.pass();
    return undefined;
  };
  const { engine } = await sendTrip();
  await until(() => engine.store.getState().transfers.length === 3);
  expect(textOf(engine)).toBe('Uploading, 1 of 4 files, 1 KB of 4 KB');
  engine.pause(...onlyGroup(engine).transfers.map(({ record }) => record.id));
  expect(textOf(engine)).toBe('Paused at 1 of 4 files, 1 KB of 4 KB.');
  engine.stop();
  gate.open();
  files.beforeAppend = () => undefined;

  const next = startEngine(hub);
  await until(() => next.engine.store.getState().transfers.length === 3);
  expect(textOf(next.engine)).toBe('Paused at 1 of 4 files, 1 KB of 4 KB.');
  next.engine.resume(...onlyGroup(next.engine).transfers.map(({ record }) => record.id));
  await until(isEmpty(next.engine));
  expect(new Set(wanted().map(({ group }) => group?.key)).size).toBe(1);
  expect(files.uploads.size).toBe(4);
});

test('a group that was deleted meanwhile is not sent any further', async () => {
  files.beforeCreate = () => problem(410);
  const { engine } = await sendTrip();
  await until(() => describeProblems(engine.store.getState().transfers) !== undefined);
  await settle(1_000);
  const { transfers } = onlyGroup(engine);
  expect(transfers).toHaveLength(4);
  for (const { phase } of transfers) {
    expect(phase).toMatchObject({ name: 'stopped', remedy: 'none' });
  }
  await engine.cancel(...transfers.map(({ record }) => record.id));
  expect(engine.store.getState().transfers).toEqual([]);
  expect(savedTransfers()).toEqual([]);
});

test('a downloaded group is one entry too, and says so once', async () => {
  const { engine, told } = startEngine(hub);
  const stored = ['a.jpg', 'b.jpg'].map((name) => files.store(name, contentOf(500)));
  engine.download(stored, { key: 'group-1', name: 'Trip', count: 2, sizeBytes: 1_000 });
  expect(textOf(engine)).toMatch(/0 of 2 files/);
  await until(() => told.downloaded.mock.calls.length > 0);
  await settle(1_000);
  expect(told.downloaded.mock.calls).toEqual([['Trip']]);
  expect(textOf(engine)).toBe('2 files downloaded to this device');
  expect(localDownloads()).toHaveLength(2);
  await engine.cancel(...onlyGroup(engine).transfers.map(({ record }) => record.id));
  expect(localDownloads()).toEqual([]);
});
