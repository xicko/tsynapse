import { File, Paths } from 'expo-file-system';

import { installFakeHub, problem } from '@/testing/fake-hub';

import { downloadStore } from '../on-device/downloads';
import { contentOf, hashOf } from '../testing/content';
import {
  localDownloads,
  onlyTransfer,
  phaseOf,
  problemOf,
  resetFileSystem,
  settle,
  startEngine,
  stopEngines,
  until,
} from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import { savedTransfers } from './saved-transfers';
import type { TransferEngine } from './transfer-engine';

jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const content = contentOf(1_200_000);
const firstPiece = 512 << 10;
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
});

afterEach(() => {
  stopEngines();
  jest.restoreAllMocks();
  jest.useRealTimers();
});

const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;
const placeOf = (engine: TransferEngine) =>
  new File(Paths.cache, 'downloads', onlyTransfer(engine).record.id, 'finished', 'holiday.mp4');
const partOf = (engine: TransferEngine) =>
  new File(Paths.cache, 'downloads', onlyTransfer(engine).record.id, 'part');

function startDownload(body = content) {
  const file = files.store('holiday.mp4', body);
  const started = startEngine(hub);
  started.engine.download([file]);
  return { ...started, file };
}

async function expectWhole(engine: TransferEngine, body = content) {
  await until(inPhase(engine, 'finished'));
  expect(hashOf(await placeOf(engine).bytes())).toBe(hashOf(body));
}

test('fetches a file in pieces, checks it and keeps it under its name', async () => {
  const { engine, told } = startDownload();
  await expectWhole(engine);
  expect(files.ranges[0]).toBe(`bytes=0-${firstPiece - 1}`);
  expect(files.ranges.length).toBeGreaterThan(1);
  expect(told.downloaded).toHaveBeenCalledWith('holiday.mp4');
  expect(partOf(engine).exists).toBe(false);
});

test('an empty file is a finished download', async () => {
  const { engine } = startDownload(new Uint8Array(0));
  await expectWhole(engine, new Uint8Array(0));
  expect(files.ranges).toEqual([]);
});

test('goes on from what is on the disk after the app restarted', async () => {
  files.beforeRead = ({ headers }) =>
    headers.get('range')?.startsWith('bytes=0-') ? undefined : new Promise(() => undefined);
  const first = startDownload();
  await until(() => files.ranges.length === 2);
  first.engine.stop();
  await settle(100);
  files.beforeRead = () => undefined;
  files.ranges.length = 0;
  const { engine } = startEngine(hub);
  await expectWhole(engine);
  expect(files.ranges[0]).toMatch(new RegExp(`^bytes=${firstPiece}-`));
});

test('waits for a hub that is away and does not repeat what arrived', async () => {
  const { engine } = startDownload();
  files.beforeRead = ({ headers }) => {
    if (headers.get('range')?.startsWith('bytes=0-')) return undefined;
    hub.reachable = false;
    throw new TypeError('Network request failed');
  };
  await until(inPhase(engine, 'waiting'));
  await settle(120_000);
  expect(phaseOf(engine)).toBe('waiting');
  hub.reachable = true;
  files.beforeRead = () => undefined;
  engine.wake();
  await expectWhole(engine);
  expect(files.ranges.filter((range) => range.startsWith('bytes=0-'))).toHaveLength(1);
});

test('a piece that is shorter than asked for is asked for again', async () => {
  files.beforeRead = () => {
    files.beforeRead = () => undefined;
    return new Response(content.slice(0, 100), {
      status: 206,
      headers: { 'content-type': 'application/octet-stream' },
    });
  };
  const { engine } = startDownload();
  await expectWhole(engine);
});

test('a piece that starts and never ends is given up and asked for again', async () => {
  let given = 0;
  files.beforeRead = () => {
    files.beforeRead = () => undefined;
    const stuck = new ReadableStream({
      pull: (controller) => {
        given += 1;
        if (given === 1) controller.enqueue(content.slice(0, 100));
        return new Promise(() => undefined);
      },
    });
    return new Response(stuck, {
      status: 206,
      headers: { 'content-type': 'application/octet-stream' },
    });
  };
  const { engine } = startDownload();
  await settle(50_000);
  expect(files.ranges).toHaveLength(1);
  await expectWhole(engine);
  expect(given).toBe(1);
  expect(files.ranges.filter((range) => range.startsWith('bytes=0-'))).toHaveLength(2);
});

test('a failed hash throws the file away, and a new start fetches all of it again', async () => {
  const damaged = content.slice();
  damaged[700_000] = (damaged[700_000] ?? 0) ^ 1;
  const { engine, told, file } = startDownload();
  files.contents.set(file.id, damaged);
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'restart' });
  expect(problemOf(engine)).toMatch(/damaged/);
  expect(onlyTransfer(engine).record.doneBytes).toBe(0);
  expect(localDownloads()).toEqual([]);
  expect(told.downloaded).not.toHaveBeenCalled();

  files.contents.set(file.id, content);
  files.ranges.length = 0;
  engine.resume(onlyTransfer(engine).record.id);
  await expectWhole(engine);
  expect(files.ranges[0]).toMatch(/^bytes=0-/);
});

test('a part that is longer than the file starts over', async () => {
  const { engine } = startDownload();
  engine.pause(onlyTransfer(engine).record.id);
  await settle(100);
  await downloadStore?.append(onlyTransfer(engine).record.id, 0, contentOf(content.length + 5, 3));
  engine.resume(onlyTransfer(engine).record.id);
  await expectWhole(engine);
});

test('a file that was deleted on the hub ends the download', async () => {
  const { engine } = startDownload();
  files.beforeRead = ({ headers }) => {
    if (!headers.get('range')?.startsWith('bytes=0-')) files.files.clear();
    return undefined;
  };
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'none' });
  expect(localDownloads()).toEqual([]);
});

test('a phone without room does not start to fetch', async () => {
  const file = files.store('huge.iso', contentOf(10), { sizeBytes: 480_000_000 });
  const { engine } = startEngine(hub);
  engine.download([file]);
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'continue' });
  expect(problemOf(engine)).toMatch(/no space/);
  expect(files.ranges).toEqual([]);
});

test('a refusal of the hub is told in its own words', async () => {
  files.beforeRead = () => problem(403, { detail: 'this device may not read files' });
  const { engine } = startDownload();
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({
    remedy: 'continue',
    problem: 'this device may not read files',
  });
});

test('pause, continue and remove', async () => {
  files.beforeRead = () => new Promise(() => undefined);
  const { engine } = startDownload();
  const { id } = onlyTransfer(engine).record;
  await until(() => files.ranges.length === 1);
  engine.pause(id);
  await settle(90_000);
  expect(phaseOf(engine)).toBe('paused');
  expect(files.ranges).toHaveLength(1);
  files.beforeRead = () => undefined;
  engine.resume(id);
  await expectWhole(engine);
  await engine.cancel(id);
  expect(phaseOf(engine)).toBe('none');
  expect(localDownloads()).toEqual([]);
  expect(savedTransfers()).toEqual([]);
});

test('asking twice for a file downloads it once, and asking for a paused one continues it', async () => {
  const { engine, file } = startDownload();
  engine.download([file]);
  expect(engine.store.getState().transfers).toHaveLength(1);
  engine.pause(onlyTransfer(engine).record.id);
  engine.download([file]);
  await expectWhole(engine);
});

test('a finished download is there after a restart, until the system removes it', async () => {
  const first = startDownload();
  await expectWhole(first.engine);
  first.engine.stop();
  const second = startEngine(hub);
  expect(phaseOf(second.engine)).toBe('finished');
  expect(second.told.downloaded).not.toHaveBeenCalled();
  placeOf(second.engine).delete();
  second.engine.stop();
  const third = startEngine(hub);
  expect(phaseOf(third.engine)).toBe('none');
  expect(savedTransfers()).toEqual([]);
});
