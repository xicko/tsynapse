import { Directory, Paths } from 'expo-file-system';

import { installFakeHub } from '@/testing/fake-hub';

import { chooseFiles, findSource } from '../on-device/sources';
import type { ChosenFile } from '../on-device/types';
import { contentOf } from '../testing/content';
import {
  localCopies,
  onlyTransfer,
  phaseOf,
  problemOf,
  resetFileSystem,
  settle,
  startEngine,
  stopEngines,
  until,
} from '../testing/engine-harness';
import { fakePhone } from '../testing/fake-documents';
import { FakeFiles } from '../testing/fake-files';

jest.mock('tsynapse-native', () => jest.requireActual<object>('../testing/fake-documents'));
jest.mock('../on-device/sources', () =>
  jest.requireActual<object>('../on-device/sources.android.ts'),
);
jest.mock('../on-device/native-digest', () =>
  jest.requireActual<object>('../testing/fake-documents'),
);

const hub = installFakeHub();
const content = contentOf(50_000);
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  fakePhone.reset();
  files = new FakeFiles(hub);
  files.uploadLimit = 10_000;
});

afterEach(() => {
  stopEngines();
  jest.useRealTimers();
});

async function pick(...uris: readonly string[]): Promise<readonly ChosenFile[]> {
  fakePhone.willPick(...uris);
  return chooseFiles({ multiple: true });
}

async function pickOne(uri: string): Promise<ChosenFile> {
  const [file] = await pick(uri);
  if (!file) throw new Error('No file was chosen.');
  return file;
}

async function interruptAfterTwoPieces(file: ChosenFile) {
  const { engine } = startEngine(hub);
  files.beforeAppend = () => {
    if (files.chunks.length > 2) return new Promise<Response>(() => undefined);
    return undefined;
  };
  await engine.upload(file);
  await until(() => files.chunks.length > 2);
  files.beforeAppend = () => undefined;
  return engine;
}

async function closeApp(engine: ReturnType<typeof startEngine>['engine']) {
  engine.stop();
  await settle();
}

test('sends a chosen file from where it lies and gives it back afterwards', async () => {
  const uri = fakePhone.store('holiday.mp4', content);
  const file = await pickOne(uri);
  expect(file).toMatchObject({ name: 'holiday.mp4', sizeBytes: content.length });
  const { engine } = startEngine(hub);
  await engine.upload(file);
  expect(localCopies()).toEqual([]);
  expect(fakePhone.permissions).toContain(uri);
  await until(() => phaseOf(engine) === 'none');
  expect(files.onlyUpload().content).toEqual(content);
  expect(fakePhone.permissions.size).toBe(0);
});

test('goes on from the same file after a restart of the app', async () => {
  const uri = fakePhone.store('holiday.mp4', content);
  await closeApp(await interruptAfterTwoPieces(await pickOne(uri)));
  const { engine } = startEngine(hub);
  expect(fakePhone.permissions).toContain(uri);
  await until(() => phaseOf(engine) === 'none');
  expect(files.onlyUpload().content).toEqual(content);
});

test.each([
  ['changed', (uri: string) => fakePhone.change(uri, contentOf(50_000, 9))],
  ['was moved', (uri: string) => fakePhone.remove(uri)],
])('asks for the file again when it %s in the meantime', async (_, happen) => {
  const uri = fakePhone.store('holiday.mp4', content);
  await closeApp(await interruptAfterTwoPieces(await pickOne(uri)));
  happen(uri);
  const { engine } = startEngine(hub);
  await until(() => phaseOf(engine) === 'stopped');
  expect(problemOf(engine)).toBe('This file changed or is gone since you chose it.');
  expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'choose' });
  expect(fakePhone.permissions.size).toBe(0);
});

test('gives a file back when it is left out or the upload is stopped', async () => {
  const [kept, leftOut] = [
    fakePhone.store('kept.txt', content),
    fakePhone.store('left-out.txt', content),
  ];
  const [first, second] = await pick(kept, leftOut);
  second?.discard();
  expect([...fakePhone.permissions]).toEqual([kept]);
  if (!first) throw new Error('No file was chosen.');
  const engine = await interruptAfterTwoPieces(first);
  await engine.cancel(onlyTransfer(engine).record.id);
  expect(fakePhone.permissions.size).toBe(0);
});

test('keeps access while another upload still reads the same file', async () => {
  const uri = fakePhone.store('twice.txt', content);
  const [one, other] = [await pickOne(uri), await pickOne(uri)];
  await one.keep('one');
  other.discard();
  expect(fakePhone.permissions).toContain(uri);
  expect(findSource('one')).toBeDefined();
});

test('copies a file that the app may only read for now', async () => {
  const uri = fakePhone.store('shared.jpg', content, { lasts: false });
  const file = await pickOne(uri);
  await file.keep('shared');
  expect(localCopies()).toEqual(['shared']);
  fakePhone.remove(uri);
  expect(await findSource('shared')?.read(0, 50_000)).toEqual(content);
});

test('says when there is no room for such a copy', async () => {
  const file = await pickOne(fakePhone.store('shared.jpg', content, { lasts: false }));
  fakePhone.isFull();
  await expect(file.keep('shared')).rejects.toThrow('This device has no room for the file.');
});

test('gives back what no upload uses, and the copies that a picker left, at the start', async () => {
  const uri = fakePhone.store('forgotten.txt', content);
  const [file] = await pick(uri);
  await file?.keep('gone');
  const leftBehind = new Directory(Paths.cache, 'DocumentPicker');
  leftBehind.create({ intermediates: true });
  startEngine(hub);
  expect(fakePhone.permissions.size).toBe(0);
  expect(leftBehind.exists).toBe(false);
});
