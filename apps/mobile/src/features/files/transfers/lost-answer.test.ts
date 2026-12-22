import { installFakeHub } from '@/testing/fake-hub';

import { contentOf } from '../testing/content';
import {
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

const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;

describe('when the answer to the first request is lost', () => {
  const loseOneAnswer = () => {
    files.afterCreate = () => {
      files.afterCreate = () => undefined;
      throw new TypeError('Network request failed');
    };
  };

  test.each([
    ['a file', content],
    ['an empty file', new Uint8Array(0)],
  ])('%s is still uploaded once', async (_, body) => {
    loseOneAnswer();
    const { engine, told } = await startUpload(body);
    await until(inPhase(engine, 'none'));
    expect(hub.countOf('post', '/uploads')).toBe(2);
    expect(files.onlyUpload().content).toEqual(body);
    expect(told.uploaded).toHaveBeenCalledTimes(1);
  });

  test('the upload goes on after a restart', async () => {
    files.afterCreate = () => {
      hub.reachable = false;
      throw new TypeError('Network request failed');
    };
    const first = await startUpload();
    await until(inPhase(first.engine, 'waiting'));
    first.engine.stop();
    await settle(100);
    files.afterCreate = () => undefined;
    hub.reachable = true;
    const { engine } = startEngine(hub);
    await until(inPhase(engine, 'none'));
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('a new start after the hub dropped the upload is a new request', async () => {
    const keys: (string | null)[] = [];
    files.beforeCreate = ({ headers }) => {
      keys.push(headers.get('idempotency-key'));
      return undefined;
    };
    files.beforeAppend = () => {
      files.uploads.clear();
      files.beforeAppend = () => undefined;
      return undefined;
    };
    const { engine } = await startUpload();
    await until(inPhase(engine, 'stopped'));
    engine.resume(onlyTransfer(engine).record.id);
    await until(inPhase(engine, 'none'));
    expect(new Set(keys).size).toBe(2);
    expect(keys.join(' ')).toMatch(/^[\w-]{8,64} [\w-]{8,64}$/);
  });
});
