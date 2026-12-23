import { Platform } from 'react-native';

import { installFakeHub } from '@/testing/fake-hub';

import { chosenFrom, dropUnknownSources } from '../on-device/sources.web';
import { browserFile } from '../testing/browser-file';
import { contentOf } from '../testing/content';
import {
  onlyTransfer,
  phaseOf,
  problemOf,
  settle,
  startEngine,
  stopEngines,
  until,
} from '../testing/engine-harness';
import { FakeChannel } from '../testing/fake-channel';
import { FakeComputer } from '../testing/fake-computer';
import { FakeFiles } from '../testing/fake-files';
import type { TransferEngine } from './transfer-engine';

jest.mock('../on-device/downloads', () => jest.requireActual<object>('../on-device/downloads.web'));
jest.mock('../on-device/sources', () => jest.requireActual<object>('../on-device/sources.web'));
jest.mock('../on-device/tab-claims', () =>
  jest.requireActual<object>('../on-device/tab-claims.web'),
);

const hub = installFakeHub();
const content = contentOf(50_000);
const desk = { id: 'desk-1', name: 'desk' };
const never = () => new Promise<undefined>(() => undefined);
const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;
const original = globalThis.location;
let files: FakeFiles;
let computer: FakeComputer;

function openPageOver(protocol: string) {
  Object.assign(globalThis, { location: { protocol } });
}

beforeEach(() => {
  jest.useFakeTimers();
  jest.replaceProperty(Platform, 'OS', 'web');
  openPageOver('http:');
  Object.assign(globalThis, { BroadcastChannel: FakeChannel });
  files = new FakeFiles(hub);
  computer = new FakeComputer(hub);
});

afterEach(() => {
  stopEngines();
  jest.restoreAllMocks();
  jest.useRealTimers();
  Object.assign(globalThis, { location: original });
});

async function send() {
  const started = startEngine(hub);
  await started.engine.upload(chosenFrom(browserFile('holiday.mp4', content)), undefined, desk);
  return started;
}

async function reloadPage(engine: TransferEngine) {
  engine.stop();
  await settle(100);
  dropUnknownSources(new Set());
  computer.beforeAppend = () => undefined;
  computer.afterAppend = () => undefined;
  return startEngine(hub);
}

test('a page that was reloaded in the middle goes on with the same file only', async () => {
  computer.beforeAppend = ({ headers }) =>
    headers.get('upload-offset') === '20000' ? never() : undefined;
  const first = await send();
  await until(() => computer.chunks.length === 3);
  const { engine } = await reloadPage(first.engine);
  await until(inPhase(engine, 'needs-file'));
  expect(onlyTransfer(engine).record.doneBytes).toBe(20_000);

  const { id } = onlyTransfer(engine).record;
  await engine.choose(id, chosenFrom(browserFile('other.mp4', contentOf(50_000, 9))));
  await until(() => problemOf(engine) === 'That is a different file.');
  await engine.choose(id, chosenFrom(browserFile('holiday.mp4', content)));
  await until(inPhase(engine, 'finished'));
  expect(computer.stored).toEqual([content]);
  expect(files.uploads.size).toBe(0);
});

test('a page that was reloaded after the last byte does not ask for the file', async () => {
  computer.afterAppend = ({ headers }) =>
    headers.get('upload-offset') === '40000' ? never() : undefined;
  const first = await send();
  await until(() => computer.stored.length === 1);
  const { engine } = await reloadPage(first.engine);
  await until(inPhase(engine, 'finished'));
  expect(computer.stored).toHaveLength(1);
  expect(files.uploads.size).toBe(0);
});

test('a page that was opened over HTTPS uses the hub without trying', async () => {
  openPageOver('https:');
  const { engine } = await send();
  await until(inPhase(engine, 'finished'));
  expect(computer.keys).toEqual([]);
  expect(files.onlyUpload().content).toEqual(content);
  expect(files.onlyUpload().wanted.recipientId).toBe('desk-1');
});
