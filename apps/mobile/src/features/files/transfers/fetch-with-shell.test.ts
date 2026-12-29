import { Platform } from 'react-native';

import type { DeliveryProgress, FetchEnd, FetchOrder } from '@/desktop/desktop-shell';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';

import { contentOf, hashOf } from '../testing/content';
import {
  onlyTransfer,
  phaseOf,
  problemOf,
  settle,
  startEngine,
  stopEngines,
  until,
} from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import { savedTransfers } from './saved-transfers';
import type { TransferEngine } from './transfer-engine';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));
jest.mock('../on-device/downloads', () => jest.requireActual<object>('../on-device/downloads.web'));
jest.mock('../on-device/sources', () => jest.requireActual<object>('../on-device/sources.web'));
jest.mock('../on-device/tab-claims', () => ({ openTabClaims: undefined }));

type Fetch = {
  readonly order: FetchOrder;
  readonly tell: (doneBytes: number) => void;
  readonly end: (end: FetchEnd) => void;
  readonly fail: (problem: string) => void;
};

const hub = installFakeHub();
const shell = installFakeShell();
const content = contentOf(50_000);
const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;
let files: FakeFiles;
let fetches: Fetch[];

beforeEach(() => {
  jest.useFakeTimers();
  jest.replaceProperty(Platform, 'OS', 'web');
  files = new FakeFiles(hub);
  fetches = [];
  shell.calls.fetchFile.mockImplementation(
    (order, onProgress) =>
      new Promise<FetchEnd>((end, reject) => {
        const tell = (doneBytes: number) =>
          onProgress({ step: 'hub', doneBytes, uploadId: null } satisfies DeliveryProgress);
        fetches.push({ order, tell, end, fail: (problem) => reject(new Error(problem)) });
      }),
  );
  shell.calls.stopDelivery.mockImplementation((id) => {
    fetches.findLast(({ order }) => order.id === id)?.fail('it was stopped');
    return Promise.resolve();
  });
});

afterEach(() => {
  stopEngines();
  jest.restoreAllMocks();
  jest.useRealTimers();
});

function fetched(index = 0): Fetch {
  const found = fetches[index];
  if (!found) throw new Error(`${fetches.length} files were fetched`);
  return found;
}

async function startDownload() {
  const file = files.store('holiday.mp4', content);
  const started = startEngine(hub);
  started.engine.download([file]);
  await until(() => fetches.length === 1);
  return { ...started, file };
}

test('the app of the computer fetches a file, and the page reads nothing', async () => {
  const { engine, told, file } = await startDownload();
  const { order, tell, end } = fetched();
  expect(order).toMatchObject({
    fileId: file.id,
    name: 'holiday.mp4',
    sizeBytes: 50_000,
    sha256: hashOf(content),
  });
  tell(25_000);
  expect(onlyTransfer(engine).record.doneBytes).toBe(25_000);
  expect(phaseOf(engine)).toBe('moving');
  end('fetched');
  await until(inPhase(engine, 'none'));
  expect(told.downloaded).toHaveBeenCalledWith('holiday.mp4');
  expect(files.ranges).toEqual([]);
  expect(savedTransfers()).toEqual([]);
});

test('a download goes on under the same request after the app was open again', async () => {
  const first = await startDownload();
  fetched().tell(25_000);
  first.engine.stop();
  await settle();
  const { engine } = startEngine(hub);
  await until(() => fetches.length === 2);
  expect(fetched(1).order.request).toBe(fetched().order.request);
  expect(fetched(1).order.id).not.toBe(fetched().order.id);
  expect(onlyTransfer(engine).record.doneBytes).toBe(25_000);
  fetched(1).end('fetched');
  await until(inPhase(engine, 'none'));
});

test('a pause keeps what arrived, and only a cancelled download is forgotten', async () => {
  const { engine } = await startDownload();
  const { id } = onlyTransfer(engine).record;
  engine.pause(id);
  await settle();
  expect(phaseOf(engine)).toBe('paused');
  expect(shell.calls.stopDelivery).toHaveBeenCalledWith(fetched().order.id);
  expect(shell.calls.forgetDownload).not.toHaveBeenCalled();
  engine.resume(id);
  await until(() => fetches.length === 2);
  await engine.cancel(id);
  expect(phaseOf(engine)).toBe('none');
  expect(shell.calls.forgetDownload.mock.calls).toEqual([
    [expect.any(String), fetched().order.request],
  ]);
});

test('waits for a hub that is away and goes on by itself', async () => {
  const { engine } = await startDownload();
  hub.reachable = false;
  fetched().end('away');
  await until(inPhase(engine, 'waiting'));
  hub.reachable = true;
  engine.wake();
  await until(() => fetches.length === 2);
  fetched(1).end('fetched');
  await until(inPhase(engine, 'none'));
});

test('a program that keeps breaking is given up and can be asked again', async () => {
  shell.calls.fetchFile.mockRejectedValue(new Error('it was interrupted'));
  const file = files.store('holiday.mp4', content);
  const { engine } = startEngine(hub);
  engine.download([file]);
  await until(inPhase(engine, 'stopped'), 600_000);
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'continue' });
});

test.each([
  ['gone', 'This file is no longer on the hub.'],
  ['damaged', 'What arrived is damaged, so it was deleted.'],
  ['full', 'This computer has no space for the file. Free some space, then continue.'],
  ['shut', 'The app cannot write to the folder for downloads of this computer.'],
] as const)('says why a download ended: %s', async (end, problem) => {
  const { engine } = await startDownload();
  fetched().end(end);
  await until(inPhase(engine, 'stopped'));
  expect(problemOf(engine)).toBe(problem);
});

test('a folder arrives as a folder and is told once', async () => {
  const [one, two] = [files.store('a.jpg', content), files.store('b.jpg', content)];
  const { engine, told } = startEngine(hub);
  const group = { key: 'g1', name: 'Trip', count: 2, sizeBytes: 100_000 };
  engine.download([one, { ...two, folder: 'day 1' }], group);
  await until(() => fetches.length === 2);
  expect(fetched(1).order).toMatchObject({
    folder: 'day 1',
    group: { key: 'g1', name: 'Trip', count: 2 },
  });
  fetched().end('fetched');
  await settle();
  expect(told.downloaded).not.toHaveBeenCalled();
  fetched(1).end('fetched');
  await until(() => told.downloaded.mock.calls.length === 1);
  expect(told.downloaded).toHaveBeenCalledWith('Trip');
  expect(shell.calls.tellDownload.mock.calls).toEqual([['Trip']]);
});
