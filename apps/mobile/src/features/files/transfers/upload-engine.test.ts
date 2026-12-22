import { File, Paths } from 'expo-file-system';

import { storage } from '@/storage/storage';
import { installFakeHub, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { contentOf, hashOf, joined } from '../testing/content';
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
import { FakeFiles } from '../testing/fake-files';
import { pickFile } from '../testing/fake-picker';
import { savedTransfers } from './saved-transfers';

jest.mock('expo-document-picker', () => jest.requireActual<object>('../testing/fake-picker'));
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const pieceSize = 10_000;
const content = contentOf(50_000);
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  files.uploadLimit = pieceSize;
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

const finished = (engine: Parameters<typeof phaseOf>[0]) => () => phaseOf(engine) === 'none';
const inPhase = (engine: Parameters<typeof phaseOf>[0], name: string) => () =>
  phaseOf(engine) === name;

describe('sending a file', () => {
  test('sends the hash first, then the file in small pieces, and forgets the copy', async () => {
    const { engine, told } = await startUpload();
    await until(finished(engine));
    const { wanted, content: arrived } = files.onlyUpload();
    expect(wanted).toMatchObject({
      name: 'holiday.mp4',
      sizeBytes: content.length,
      sha256: hashOf(content),
    });
    expect(arrived).toEqual(content);
    expect(files.chunks.map(({ offset }) => offset)).toEqual([0, 10_000, 20_000, 30_000, 40_000]);
    expect(told.uploaded).toHaveBeenCalledTimes(1);
    expect(localCopies()).toEqual([]);
    expect(savedTransfers()).toEqual([]);
  });

  test('sends a large file in pieces of a few megabytes, whatever the hub would allow', async () => {
    files.uploadLimit = 64 << 20;
    const large = contentOf(9_000_000);
    const { engine } = await startUpload(large);
    await until(finished(engine));
    const lengths = files.chunks.map(({ length }) => length);
    expect(Math.max(...lengths)).toBe(4 << 20);
    expect(lengths[0]).toBe(512 << 10);
    expect(hashOf(files.onlyUpload().content)).toBe(hashOf(large));
  });

  test('an empty file is finished as soon as the hub knows it', async () => {
    const { engine, told } = await startUpload(new Uint8Array(0));
    await until(finished(engine));
    expect(files.chunks).toEqual([]);
    expect(files.onlyUpload().wanted.sha256).toBe(hashOf(new Uint8Array(0)));
    expect(told.uploaded).toHaveBeenCalledTimes(1);
  });

  test('says when the hub deletes the file, counted from the moment it is asked', async () => {
    const { engine } = startEngine(hub);
    await engine.upload(await pickFile('a.txt', contentOf(10)), 3_600);
    const before = Date.now();
    await until(finished(engine));
    const expiry = Date.parse(files.onlyUpload().wanted.expiresAt ?? '');
    expect(expiry - before).toBeGreaterThanOrEqual(3_600_000);
    expect(expiry - before).toBeLessThan(3_610_000);
  });

  test('sends two files at a time and the third one after them', async () => {
    const gate = createGate();
    files.beforeCreate = async () => {
      await gate.pass();
      return undefined;
    };
    const { engine } = startEngine(hub);
    for (const name of ['one', 'two', 'three']) {
      await engine.upload(await pickFile(name, contentOf(100)));
    }
    await settle(500);
    expect(hub.countOf('post', '/uploads')).toBe(2);
    expect(engine.store.getState().transfers.at(-1)?.phase.name).toBe('queued');
    gate.open();
    await until(() => engine.store.getState().transfers.length === 0);
    expect(hub.countOf('post', '/uploads')).toBe(3);
  });
});

describe('continuing where the hub is', () => {
  test('after an answer with another offset', async () => {
    let answered = false;
    files.beforeAppend = ({ bytes }) => {
      if (answered) return undefined;
      answered = true;
      files.receive(bytes.slice(0, 1_000));
      return problem(409, {}, { 'Upload-Offset': '1000' });
    };
    const { engine } = await startUpload();
    await until(finished(engine));
    expect(files.chunks[1]?.offset).toBe(1_000);
    expect(files.onlyUpload().content).toEqual(content);
    expect(hub.countOf('get', '/uploads/{uploadId}')).toBe(0);
  });

  test('after the hub stopped in the middle of a chunk', async () => {
    let stops = 3;
    files.beforeAppend = ({ bytes }) => {
      if (stops === 0) return undefined;
      stops -= 1;
      files.receive(bytes.slice(0, 5_000));
      return problem(503, { detail: 'the hub is stopping' });
    };
    const { engine } = await startUpload();
    await until(finished(engine));
    expect(files.chunks.slice(0, 4).map(({ offset }) => offset)).toEqual([
      0, 5_000, 10_000, 15_000,
    ]);
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('after the connection broke and the hub kept a part', async () => {
    const { engine } = await startUpload();
    files.beforeAppend = ({ bytes }) => {
      files.beforeAppend = () => undefined;
      files.receive(bytes.slice(0, 7_000));
      hub.reachable = false;
      throw new TypeError('Network request failed');
    };
    await until(inPhase(engine, 'waiting'));
    await settle(60_000);
    expect(phaseOf(engine)).toBe('waiting');
    hub.reachable = true;
    engine.wake();
    await until(finished(engine));
    expect(files.chunks[1]?.offset).toBe(7_000);
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('after the answer to the last piece was lost', async () => {
    files.beforeAppend = ({ bytes }) => {
      files.receive(bytes);
      throw new TypeError('Network request failed');
    };
    const { engine, told } = await startUpload(contentOf(1_000));
    await until(finished(engine));
    expect(files.chunks).toHaveLength(1);
    expect(told.uploaded).toHaveBeenCalledTimes(1);
  });

  test('also when the hub went back to an earlier offset', async () => {
    let appended = 0;
    files.beforeAppend = () => {
      appended += 1;
      if (appended === 2) files.onlyUpload().content = content.slice(0, 200);
      return undefined;
    };
    const { engine } = await startUpload();
    await until(finished(engine));
    expect(files.chunks[2]?.offset).toBe(200);
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('after the app restarted, from what the hub has and not from what the phone noted', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const first = await startUpload();
    await until(() => files.chunks.length === 1);
    first.engine.stop();
    await settle(100);
    files.receive(content.slice(0, 12_345));
    files.beforeAppend = () => undefined;

    const { engine, told } = startEngine(hub);
    await until(finished(engine));
    expect(files.chunks[1]?.offset).toBe(12_345);
    expect(files.onlyUpload().content).toEqual(content);
    expect(hub.countOf('post', '/uploads')).toBe(1);
    expect(told.uploaded).toHaveBeenCalledTimes(1);
  });

  test('stops asking when the hub refuses again and again without any progress', async () => {
    files.beforeAppend = () => problem(409, { detail: 'still arriving' }, { 'Upload-Offset': '0' });
    const { engine } = await startUpload();
    await until(inPhase(engine, 'stopped'), 600_000);
    expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'continue' });
    expect(files.chunks.length).toBeLessThan(15);
    files.beforeAppend = () => undefined;
    engine.resume(onlyTransfer(engine).record.id);
    await until(finished(engine));
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('waits longer each time, also when the hub answers everything but the pieces', async () => {
    files.beforeAppend = () => {
      throw new TypeError('Network request failed');
    };
    const { engine } = await startUpload();
    await settle(300_000);
    expect(phaseOf(engine)).toBe('waiting');
    expect(files.chunks.length).toBeLessThan(25);
  });
});

describe('when the hub says no', () => {
  test('a failed hash is told, and a new start sends the whole file again', async () => {
    files.beforeAppend = ({ bytes }) => {
      bytes[0] = (bytes[0] ?? 0) ^ 1;
      files.beforeAppend = () => undefined;
      return undefined;
    };
    const { engine, told } = await startUpload();
    await until(inPhase(engine, 'stopped'));
    const { record, phase } = onlyTransfer(engine);
    expect(phase).toMatchObject({ remedy: 'restart' });
    expect(problemOf(engine)).toMatch(/not the same/);
    expect(record).toMatchObject({ uploadId: undefined, sha256: undefined, doneBytes: 0 });
    expect(told.uploaded).not.toHaveBeenCalled();

    files.chunks.length = 0;
    engine.resume(record.id);
    await until(finished(engine));
    expect(files.chunks[0]?.offset).toBe(0);
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('a full disk stops the upload and keeps what arrived', async () => {
    const { engine } = await startUpload();
    files.beforeAppend = ({ headers }) => {
      const offset = headers.get('upload-offset') ?? '0';
      return offset === '0' ? undefined : problem(507, {}, { 'Upload-Offset': offset });
    };
    await until(inPhase(engine, 'stopped'));
    const { record, phase } = onlyTransfer(engine);
    expect(phase).toMatchObject({ remedy: 'continue' });
    expect(problemOf(engine)).toMatch(/no room/);
    expect(files.chunks).toHaveLength(2);
    const kept = files.onlyUpload().content.length;
    expect(record.doneBytes).toBe(kept);
    expect(kept).toBeGreaterThan(0);

    files.beforeAppend = () => undefined;
    engine.resume(record.id);
    await until(finished(engine));
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('a full disk before the first byte', async () => {
    files.beforeCreate = () => problem(507);
    const { engine } = await startUpload();
    await until(inPhase(engine, 'stopped'));
    expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'continue' });
    expect(files.chunks).toEqual([]);
  });

  test('an upload the hub dropped starts again only when asked', async () => {
    const { engine } = await startUpload();
    files.beforeAppend = () => {
      files.uploads.clear();
      files.beforeAppend = () => undefined;
      return undefined;
    };
    await until(inPhase(engine, 'stopped'));
    expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'restart' });
    await settle(120_000);
    expect(hub.countOf('post', '/uploads')).toBe(1);
    engine.resume(onlyTransfer(engine).record.id);
    await until(finished(engine));
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('a stopped upload is still stopped after a restart', async () => {
    files.beforeCreate = () => problem(507);
    const first = await startUpload();
    await until(inPhase(first.engine, 'stopped'));
    first.engine.stop();
    const { engine } = startEngine(hub);
    await settle(5_000);
    expect(onlyTransfer(engine).phase).toMatchObject({ name: 'stopped', remedy: 'continue' });
    expect(hub.countOf('post', '/uploads')).toBe(1);
  });
});

describe('pausing and cancelling', () => {
  test('a pause ends the running piece, survives a restart and goes on when asked', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const first = await startUpload();
    await until(() => files.chunks.length === 1);
    first.engine.pause(onlyTransfer(first.engine).record.id);
    await settle(60_000);
    expect(phaseOf(first.engine)).toBe('paused');
    expect(files.chunks).toHaveLength(1);
    first.engine.stop();

    files.beforeAppend = () => undefined;
    const { engine } = startEngine(hub);
    await settle(60_000);
    expect(phaseOf(engine)).toBe('paused');
    expect(files.chunks).toHaveLength(1);
    engine.resume(onlyTransfer(engine).record.id);
    await until(finished(engine));
    expect(files.onlyUpload().content).toEqual(content);
  });

  test('a pause while the hub opens the upload does not lose it', async () => {
    const gate = createGate();
    files.beforeCreate = async () => {
      await gate.pass();
      return undefined;
    };
    const { engine } = await startUpload();
    await until(() => gate.wasReached());
    const { id } = onlyTransfer(engine).record;
    engine.pause(id);
    gate.open();
    await settle(100);
    expect(phaseOf(engine)).toBe('paused');
    expect(files.chunks).toEqual([]);
    engine.resume(id);
    await until(finished(engine));
    expect(hub.countOf('post', '/uploads')).toBe(1);
  });

  test('pressing pause and continue quickly sends every byte once', async () => {
    const { engine } = await startUpload();
    const { id } = onlyTransfer(engine).record;
    for (let press = 0; press < 5; press += 1) {
      engine.pause(id);
      engine.resume(id);
      await settle(3);
    }
    await until(finished(engine));
    expect(files.onlyUpload().content).toEqual(content);
    expect(files.uploads.size).toBe(1);
  });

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
});

describe('what the device keeps', () => {
  test('a copy that is gone asks for the file and discards the old upload', async () => {
    const { engine } = await startUpload();
    files.beforeAppend = ({ headers }) => {
      if (headers.get('upload-offset') !== '0') return undefined;
      const [copy = ''] = localCopies();
      new File(Paths.cache, 'uploads', copy).delete();
      return undefined;
    };
    await until(inPhase(engine, 'stopped'));
    expect(onlyTransfer(engine).phase).toMatchObject({ remedy: 'choose' });
    await until(() => files.uploads.size === 0);

    files.beforeAppend = () => undefined;
    const other = contentOf(500, 3);
    await engine.choose(onlyTransfer(engine).record.id, await pickFile('new name.txt', other));
    await until(finished(engine));
    expect(files.onlyUpload().wanted).toMatchObject({ name: 'new name.txt', sizeBytes: 500 });
    expect(files.onlyUpload().content).toEqual(other);
  });

  test('a copy the system removed while the app was closed continues with the same file', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const first = await startUpload();
    await until(() => files.chunks.length === 1);
    first.engine.stop();
    await settle(100);
    files.receive(content.slice(0, 4_000));
    files.beforeAppend = () => undefined;
    const [copy = ''] = localCopies();
    new File(Paths.cache, 'uploads', copy).delete();

    const { engine } = startEngine(hub);
    await until(inPhase(engine, 'needs-file'));
    expect(onlyTransfer(engine).record.doneBytes).toBe(4_000);
    await engine.choose(onlyTransfer(engine).record.id, await pickFile('holiday.mp4', content));
    await until(finished(engine));
    expect(files.chunks[1]?.offset).toBe(4_000);
    expect(files.onlyUpload().content).toEqual(joined([content]));
  });

  test('a chosen file that was not compared yet is compared after a restart', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const first = await startUpload();
    await until(() => files.chunks.length === 1);
    first.engine.stop();
    await settle(100);
    const [copy = ''] = localCopies();
    new File(Paths.cache, 'uploads', copy).delete();
    const second = startEngine(hub);
    await until(inPhase(second.engine, 'needs-file'));
    const { id } = onlyTransfer(second.engine).record;
    await second.engine.choose(id, await pickFile('holiday.mp4', contentOf(content.length, 3)));
    second.engine.stop();
    files.beforeAppend = () => undefined;

    const { engine } = startEngine(hub);
    await until(inPhase(engine, 'needs-file'));
    expect(files.chunks).toHaveLength(1);
    expect(localCopies()).toEqual([]);
  });

  test('copies that belong to no transfer are deleted at the start', async () => {
    const stray = await pickFile('stray.txt', contentOf(10));
    await stray.keep('upload-stray');
    expect(localCopies()).toEqual(['upload-stray']);
    startEngine(hub);
    expect(localCopies()).toEqual([]);
  });

  test('damaged notes are ignored', async () => {
    storage.set('transfer/broken', '{"id":');
    storage.set('transfer/other', JSON.stringify({ kind: 'upload', id: 'other' }));
    storage.set('transfer/null', 'null');
    const { engine } = startEngine(hub);
    await settle(1_000);
    expect(phaseOf(engine)).toBe('none');
    await engine.upload(await pickFile('a.txt', contentOf(10)));
    await until(finished(engine));
  });

  test('an upload for another hub is neither sent here nor lost', async () => {
    files.beforeAppend = () => new Promise(() => undefined);
    const first = await startUpload();
    await until(() => files.chunks.length === 1);
    first.engine.stop();
    const { engine } = startEngine(hub, 'http://other.test:7420');
    await settle(10_000);
    expect(phaseOf(engine)).toBe('none');
    expect(savedTransfers()).toHaveLength(1);
    expect(localCopies()).toHaveLength(1);
  });
});
