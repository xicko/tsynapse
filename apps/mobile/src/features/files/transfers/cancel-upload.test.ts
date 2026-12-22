import { installFakeHub, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { contentOf } from '../testing/content';
import {
  localCopies,
  onlyTransfer,
  phaseOf,
  resetFileSystem,
  settle,
  startEngine,
  stopEngines,
  until,
} from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import { pickFile } from '../testing/fake-picker';
import { savedTransfers } from './saved-transfers';
import type { TransferEngine } from './transfer-engine';

jest.mock('expo-document-picker', () => jest.requireActual<object>('../testing/fake-picker'));
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const content = contentOf(50_000);
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  files.uploadLimit = 10_000;
});

afterEach(() => {
  stopEngines();
  jest.useRealTimers();
});

async function startUpload(body = content) {
  const started = startEngine(hub);
  await started.engine.upload(await pickFile('holiday.mp4', body));
  return started;
}

const cancel = (engine: TransferEngine) => engine.cancel(onlyTransfer(engine).record.id);
const nothingSaved = () => savedTransfers().length === 0;

async function cancelWithoutHub(received = 0) {
  files.beforeAppend = () => new Promise(() => undefined);
  const started = await startUpload();
  await until(() => files.chunks.length === 1);
  files.receive(content.slice(0, received));
  hub.reachable = false;
  void cancel(started.engine);
  await settle(120_000);
  expect(phaseOf(started.engine)).toBe('none');
  expect(localCopies()).toEqual([]);
  expect(files.uploads.size).toBe(1);
  return started;
}

describe('with the hub in reach', () => {
  test('a cancelled upload is gone here and on the hub', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const { engine, told } = await startUpload();
    await until(() => files.chunks.length === 1);
    await engine.cancel(onlyTransfer(engine).record.id);
    expect(phaseOf(engine)).toBe('none');
    expect(files.uploads.size).toBe(0);
    expect(localCopies()).toEqual([]);
    expect(savedTransfers()).toEqual([]);
    expect(told.tooLate).not.toHaveBeenCalled();
  });

  test('a cancel while the hub opens the upload still discards it', async () => {
    const gate = createGate();
    files.beforeCreate = async () => {
      await gate.pass();
      return undefined;
    };
    const { engine } = await startUpload();
    await until(() => gate.wasReached());
    const cancelled = engine.cancel(onlyTransfer(engine).record.id);
    expect(phaseOf(engine)).toBe('none');
    gate.open();
    await settle(100);
    await cancelled;
    expect(files.uploads.size).toBe(0);
    expect(savedTransfers()).toEqual([]);
  });

  test('a cancel that comes too late says that the file is on the hub', async () => {
    const gate = createGate();
    files.beforeAppend = async ({ bytes }) => {
      files.receive(bytes);
      await gate.pass();
      return undefined;
    };
    const { engine, told } = await startUpload(contentOf(1_000));
    await until(() => gate.wasReached());
    await engine.cancel(onlyTransfer(engine).record.id);
    expect(told.tooLate).toHaveBeenCalledWith('holiday.mp4');
    expect(told.uploaded).not.toHaveBeenCalled();
  });

  test('an upload that the hub never heard of is dropped without asking it', async () => {
    files.beforeCreate = () => problem(507);
    const { engine, told } = await startUpload();
    await until(() => phaseOf(engine) === 'stopped');
    hub.requests.length = 0;
    await cancel(engine);
    expect(hub.requests).toEqual([]);
    expect(nothingSaved()).toBe(true);
    expect(told.tooLate).not.toHaveBeenCalled();
  });

  test('a hub that fails is asked again', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const { engine } = await startUpload();
    await until(() => files.chunks.length === 1);
    hub.fail('delete', '/uploads/{uploadId}', 500);
    void cancel(engine);
    await settle(5_000);
    expect(files.uploads.size).toBe(1);
    const { uploads } = files;
    files = new FakeFiles(hub);
    for (const [id, upload] of uploads) files.uploads.set(id, upload);
    await until(nothingSaved);
    expect(files.uploads.size).toBe(0);
  });
});

describe('while the hub cannot be reached', () => {
  test('the upload is discarded once the hub is back', async () => {
    const { engine, told } = await cancelWithoutHub();
    hub.reachable = true;
    engine.wake();
    await until(nothingSaved);
    expect(files.uploads.size).toBe(0);
    expect(told.tooLate).not.toHaveBeenCalled();
  });

  test('the upload is discarded after a restart', async () => {
    const first = await cancelWithoutHub();
    first.engine.stop();
    await settle(100);
    hub.reachable = true;
    const { engine } = startEngine(hub);
    expect(phaseOf(engine)).toBe('none');
    await until(nothingSaved);
    expect(files.uploads.size).toBe(0);
  });

  test('a file that had arrived as a whole is reported once the hub is back', async () => {
    const { engine, told } = await cancelWithoutHub(content.length);
    expect(told.tooLate).not.toHaveBeenCalled();
    hub.reachable = true;
    engine.wake();
    await until(nothingSaved);
    expect(told.tooLate).toHaveBeenCalledTimes(1);
    expect(told.tooLate).toHaveBeenCalledWith('holiday.mp4');
    expect(told.uploaded).not.toHaveBeenCalled();
  });

  test('an upload whose id never reached the phone is discarded as well', async () => {
    files.afterCreate = () => {
      hub.reachable = false;
      throw new TypeError('Network request failed');
    };
    const { engine } = await startUpload();
    await until(() => phaseOf(engine) === 'waiting');
    void cancel(engine);
    await settle(1_000);
    expect(files.uploads.size).toBe(1);
    files.afterCreate = () => undefined;
    hub.reachable = true;
    engine.wake();
    await until(nothingSaved);
    expect(files.uploads.size).toBe(0);
  });
});
