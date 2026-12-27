import { Platform } from 'react-native';

import type { DeliveredWay, DeliveryProgress, FileToSend, FileWish } from '@/desktop/desktop-shell';
import { installFakeHub } from '@/testing/fake-hub';
import { findShell, installFakeShell } from '@/testing/fake-shell';

import { takeFromShell } from '../on-device/shell-files.web';
import type { ChosenFile } from '../on-device/types';
import { contentOf } from '../testing/content';
import { onlyTransfer, phaseOf, startEngine, stopEngines, until } from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import type { TransferEngine } from './transfer-engine';
import type { Recipient } from './transfer';
import { describeTransfer } from './transfer-text';

jest.mock('../on-device/downloads', () => jest.requireActual<object>('../on-device/downloads.web'));
jest.mock('../on-device/sources', () => jest.requireActual<object>('../on-device/sources.web'));
jest.mock('../on-device/tab-claims', () => ({ openTabClaims: undefined }));

type Delivery = {
  readonly wish: FileWish;
  readonly tell: (progress: DeliveryProgress) => void;
  readonly end: (way: DeliveredWay) => void;
  readonly fail: (problem: string) => void;
};

const hub = installFakeHub();
const shell = installFakeShell();
const content = contentOf(50_000);
const holiday = { id: 7, name: 'holiday.mp4', folder: null, mediaType: null, sizeBytes: 50_000 };
const pixel = { id: 'pixel', name: 'Pixel', way: 'hub', fetchesStraight: true } as const;
const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;
const said = (engine: TransferEngine) => describeTransfer(onlyTransfer(engine), Date.now());
let files: FakeFiles;
let deliveries: Delivery[];

beforeEach(() => {
  jest.useFakeTimers();
  jest.replaceProperty(Platform, 'OS', 'web');
  files = new FakeFiles(hub);
  deliveries = [];
  shell.calls.readFileToSend.mockImplementation((_, start, end) =>
    Promise.resolve(content.slice(start, end).buffer),
  );
  shell.calls.deliverFile.mockImplementation(
    (_, wish, tell) =>
      new Promise<DeliveredWay>((end, reject) => {
        deliveries.push({ wish, tell, end, fail: (problem) => reject(new Error(problem)) });
      }),
  );
  shell.calls.stopDelivery.mockImplementation((id) => {
    deliveries.findLast(({ wish }) => wish.id === id)?.fail('it was stopped');
    return Promise.resolve();
  });
});

afterEach(() => {
  stopEngines();
  jest.restoreAllMocks();
  jest.useRealTimers();
});

async function chosen(...found: readonly FileToSend[]): Promise<readonly ChosenFile[]> {
  shell.calls.takeFilesToSend.mockResolvedValue({
    files: found,
    count: found.length,
    unread: null,
  });
  const known = findShell();
  return (known && (await takeFromShell(known)))?.files ?? [];
}

function delivery(index = 0): Delivery {
  const found = deliveries[index];
  if (!found) throw new Error(`${deliveries.length} files were handed over`);
  return found;
}

async function send(recipient: Recipient = pixel) {
  const started = startEngine(hub);
  const [file] = await chosen(holiday);
  if (file) await started.engine.upload(file, 60, recipient);
  return started;
}

async function handOver() {
  const started = await send();
  await until(() => deliveries.length === 1);
  return started;
}

test('a file that the shell knows goes straight to a phone, and the page reads nothing', async () => {
  const { engine, told } = await handOver();
  const { wish, tell, end } = delivery();
  expect(shell.calls.deliverFile.mock.calls[0]?.[0]).toBe(7);
  expect(wish).toEqual({
    id: wish.id,
    request: onlyTransfer(engine).record.id,
    name: 'holiday.mp4',
    recipientId: 'pixel',
    keepSeconds: 60,
  });
  tell({ step: 'reading', doneBytes: 25_000, uploadId: null });
  expect(said(engine)).toBe('Reading the file, 50%');
  tell({ step: 'direct', doneBytes: 0, uploadId: null });
  expect(said(engine)).toBe('Connecting to Pixel');
  tell({ step: 'direct', doneBytes: 25_000, uploadId: null });
  expect(said(engine)).toBe('Sending straight to Pixel, 25 KB of 50 KB');
  end('direct');
  await until(inPhase(engine, 'finished'));
  expect(said(engine)).toBe('Arrived on Pixel. It went straight there.');
  expect(told.uploaded).toHaveBeenCalledTimes(1);
  expect(files.uploads.size).toBe(0);
  expect(shell.calls.readFileToSend).not.toHaveBeenCalled();
  expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[7]]]);
});

test('a folder keeps its name and its structure on the way', async () => {
  const { engine } = startEngine(hub);
  const [file] = await chosen({ ...holiday, folder: 'Trip/day 1' });
  const group = { key: 'group-1', name: 'Trip', count: 1, sizeBytes: 50_000 };
  if (file) await engine.upload(file, undefined, pixel, { group, folder: 'day 1' });
  await until(() => deliveries.length === 1);
  expect(delivery().wish.group).toEqual({ key: 'group-1', name: 'Trip', count: 1 });
  expect(delivery().wish.folder).toBe('day 1');
});

test('the page shows when the hub takes over, and when the phone comes late', async () => {
  const { engine } = await handOver();
  const { tell, end } = delivery();
  tell({ step: 'direct', doneBytes: 0, uploadId: null });
  tell({ step: 'hub', doneBytes: 10_000, uploadId: 'offer-1' });
  expect(said(engine)).toBe('Uploading to the hub for Pixel, 10 KB of 50 KB');
  expect(onlyTransfer(engine).record).toMatchObject({ uploadId: 'offer-1' });
  tell({ step: 'direct', doneBytes: 20_000, uploadId: null });
  expect(said(engine)).toBe('Sending straight to Pixel, 20 KB of 50 KB');
  tell({ step: 'hub', doneBytes: 50_000, uploadId: 'offer-1' });
  end('hub');
  await until(inPhase(engine, 'finished'));
  expect(said(engine)).toBe(
    'On the hub, because Pixel could not be reached directly. Pixel takes it from there.',
  );
});

test('the page sends the file through the hub when the program cannot', async () => {
  const { engine } = await handOver();
  delivery().tell({ step: 'direct', doneBytes: 20_000, uploadId: null });
  delivery().fail('it was interrupted');
  await until(inPhase(engine, 'finished'));
  expect(files.onlyUpload().content).toEqual(content);
  expect(files.onlyUpload().wanted.recipientId).toBe('pixel');
  expect(deliveries).toHaveLength(1);
});

test('a pause withdraws the file, and it is handed over again after it', async () => {
  const { engine } = await handOver();
  const { id } = onlyTransfer(engine).record;
  delivery().tell({ step: 'direct', doneBytes: 20_000, uploadId: null });
  engine.pause(id);
  expect(phaseOf(engine)).toBe('paused');
  expect(shell.calls.stopDelivery.mock.calls).toEqual([[delivery().wish.id]]);
  engine.resume(id);
  await until(() => deliveries.length === 2);
  expect(delivery(1).wish.request).toBe(id);
  expect(delivery(1).wish.id).not.toBe(delivery().wish.id);
  delivery(1).end('earlier');
  await until(inPhase(engine, 'finished'));
  expect(said(engine)).toBe('Arrived on Pixel. It went straight there.');
  expect(files.uploads.size).toBe(0);
});

test('what is cancelled leaves nothing on the hub', async () => {
  const { engine, told } = await handOver();
  delivery().tell({ step: 'hub', doneBytes: 10_000, uploadId: 'offer-1' });
  await engine.cancel(onlyTransfer(engine).record.id);
  expect(hub.countOf('delete', '/uploads/{uploadId}')).toBe(1);
  expect(phaseOf(engine)).toBe('none');
  expect(told.tooLate).not.toHaveBeenCalled();
});

test('a file that arrived in that moment is said to be too late to cancel', async () => {
  const { engine, told } = await handOver();
  delivery().tell({ step: 'direct', doneBytes: 50_000, uploadId: null });
  shell.calls.stopDelivery.mockImplementation(() => {
    delivery().end('direct');
    return Promise.resolve();
  });
  await engine.cancel(onlyTransfer(engine).record.id);
  expect(told.tooLate.mock.calls).toEqual([['holiday.mp4']]);
});

test('the owner can choose the hub instead of waiting for the phone', async () => {
  const { engine } = await handOver();
  delivery().tell({ step: 'direct', doneBytes: 0, uploadId: null });
  engine.takeTheHub(onlyTransfer(engine).record.id);
  await until(inPhase(engine, 'finished'));
  expect(files.onlyUpload().content).toEqual(content);
  expect(deliveries).toHaveLength(1);
});

test('nothing is handed over for a phone that does not fetch', async () => {
  const { engine } = await send({ ...pixel, fetchesStraight: false });
  await until(inPhase(engine, 'finished'));
  expect(files.onlyUpload().content).toEqual(content);
  expect(deliveries).toHaveLength(0);
});
