import { installFakeHub } from '@/testing/fake-hub';

import { chosenFrom, dropUnknownSources } from '../on-device/sources.web';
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
import type { TransferEngine } from './transfer-engine';

jest.mock('../on-device/downloads', () => jest.requireActual<object>('../on-device/downloads.web'));
jest.mock('../on-device/sources', () => jest.requireActual<object>('../on-device/sources.web'));

const hub = installFakeHub();
const content = contentOf(50_000);
let files: FakeFiles;

type FakeFileOptions = { readonly onRead?: (start: number, end: number) => void };

function browserFile(name: string, body: Uint8Array, { onRead }: FakeFileOptions = {}): File {
  const slice = (start: number, end: number) => ({
    arrayBuffer: () => {
      onRead?.(start, end);
      return Promise.resolve(body.slice(start, end).buffer);
    },
  });
  const whole = () => Promise.reject(new Error('The whole file was read.'));
  return {
    name,
    type: 'video/mp4',
    size: body.length,
    slice,
    arrayBuffer: whole,
  } as unknown as File;
}

const reloadPage = () => dropUnknownSources(new Set());

beforeEach(() => {
  jest.useFakeTimers();
  files = new FakeFiles(hub);
  files.uploadLimit = 10_000;
});

afterEach(() => {
  stopEngines();
  jest.useRealTimers();
});

const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;
const choose = (engine: TransferEngine, file: File) =>
  engine.choose(onlyTransfer(engine).record.id, chosenFrom(file));

async function uploadUntilReload(received = 20_000) {
  files.beforeAppend = () => new Promise(() => undefined);
  const first = startEngine(hub);
  await first.engine.upload(chosenFrom(browserFile('holiday.mp4', content)));
  await until(() => files.chunks.length === 1);
  first.engine.stop();
  await settle(100);
  files.receive(content.slice(0, received));
  files.beforeAppend = () => undefined;
  files.chunks.length = 0;
  reloadPage();
  return startEngine(hub);
}

test('reads a file from the browser in pieces and never as a whole', async () => {
  const reads: number[] = [];
  const large = contentOf(5_000_000);
  const { engine } = startEngine(hub);
  files.uploadLimit = 64 << 20;
  const file = browserFile('a.mp4', large, { onRead: (start, end) => reads.push(end - start) });
  await engine.upload(chosenFrom(file));
  await until(inPhase(engine, 'none'));
  expect(hashOf(files.onlyUpload().content)).toBe(hashOf(large));
  expect(files.onlyUpload().wanted).toMatchObject({ mediaType: 'video/mp4' });
  expect(Math.max(...reads)).toBeLessThanOrEqual(4 << 20);
});

test('after a reload the same file continues at the offset the hub reports', async () => {
  const { engine, told } = await uploadUntilReload();
  await until(inPhase(engine, 'needs-file'));
  expect(onlyTransfer(engine).record.doneBytes).toBe(20_000);
  await choose(engine, browserFile('renamed.mp4', content));
  await until(inPhase(engine, 'none'));
  expect(files.chunks[0]?.offset).toBe(20_000);
  expect(files.onlyUpload().content).toEqual(content);
  expect(told.uploaded).toHaveBeenCalledWith('holiday.mp4');
});

test.each([
  ['another size', contentOf(49_999)],
  ['the same size', contentOf(50_000, 3)],
])('a different file with %s is refused and nothing of it is sent', async (_, other) => {
  const { engine } = await uploadUntilReload();
  await until(inPhase(engine, 'needs-file'));
  await choose(engine, browserFile('holiday.mp4', other));
  await until(() => {
    const { phase } = onlyTransfer(engine);
    return phase.name === 'needs-file' && phase.problem !== undefined;
  });
  expect(onlyTransfer(engine).phase).toMatchObject({ problem: 'That is a different file.' });
  expect(files.chunks).toEqual([]);

  await choose(engine, browserFile('holiday.mp4', content));
  await until(inPhase(engine, 'none'));
  expect(files.onlyUpload().content).toEqual(content);
});

test('a different file is refused also when the hub already dropped the upload', async () => {
  const { engine, told } = await uploadUntilReload();
  await until(inPhase(engine, 'needs-file'));
  files.uploads.clear();
  await choose(engine, browserFile('other.mp4', contentOf(50_000, 3)));
  await until(() => problemOf(engine) !== '');
  expect(onlyTransfer(engine).phase).toMatchObject({
    name: 'needs-file',
    problem: 'That is a different file.',
  });

  await choose(engine, browserFile('holiday.mp4', content));
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'restart' });
  engine.resume(onlyTransfer(engine).record.id);
  await until(inPhase(engine, 'none'));
  expect(files.onlyUpload().content).toEqual(content);
  expect(told.uploaded).toHaveBeenCalledWith('holiday.mp4');
});

test('a check of the file that was interrupted is made again', async () => {
  const { engine } = await uploadUntilReload();
  await until(inPhase(engine, 'needs-file'));
  await choose(engine, browserFile('holiday.mp4', contentOf(50_000, 3)));
  const { id } = onlyTransfer(engine).record;
  engine.pause(id);
  engine.resume(id);
  await until(() => onlyTransfer(engine).phase.name === 'needs-file');
  expect(files.chunks).toEqual([]);
});

test('a reload after the last byte arrived needs no file', async () => {
  const { engine, told } = await uploadUntilReload(content.length);
  await until(inPhase(engine, 'none'));
  expect(told.uploaded).toHaveBeenCalledTimes(1);
});

test('a reload after the hub dropped the upload says so', async () => {
  const { engine } = await uploadUntilReload();
  files.uploads.clear();
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'restart' });
});

test('a file that changed during the upload stops it and is asked for again', async () => {
  const { engine } = startEngine(hub);
  const file = browserFile('notes.txt', content, {
    onRead: () => {
      if (files.chunks.length > 1) throw new DOMException('changed', 'NotReadableError');
    },
  });
  await engine.upload(chosenFrom(file));
  await until(inPhase(engine, 'stopped'));
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'choose' });
  expect(problemOf(engine)).toMatch(/changed or is gone/);
  await settle(100);
  expect(files.uploads.size).toBe(0);
});
