import { installFakeHub, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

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
import { FakeComputer } from '../testing/fake-computer';
import { FakeFiles } from '../testing/fake-files';
import { pickFile } from '../testing/fake-picker';
import { savedTransfers } from './saved-transfers';
import type { UploadRecord } from './transfer';
import type { TransferEngine } from './transfer-engine';
import { describeTransfer } from './transfer-text';

jest.mock('expo-document-picker', () => jest.requireActual<object>('../testing/fake-picker'));
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const content = contentOf(50_000);
const desk = { id: 'desk-1', name: 'desk' };
let files: FakeFiles;
let computer: FakeComputer;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  files.uploadLimit = 10_000;
  computer = new FakeComputer(hub);
});

afterEach(() => {
  stopEngines();
  jest.useRealTimers();
});

async function send(body = content) {
  const started = startEngine(hub);
  await started.engine.upload(await pickFile('holiday.mp4', body), 3_600, desk);
  return started;
}

const inPhase = (engine: TransferEngine, name: string) => () => phaseOf(engine) === name;
const wayOf = (engine: TransferEngine) => (onlyTransfer(engine).record as UploadRecord).way;
const textOf = (engine: TransferEngine) => describeTransfer(onlyTransfer(engine), Date.now());

function expectOnlyStraight() {
  expect(computer.stored).toEqual([content]);
  expect(hub.countOf('post', '/uploads')).toBe(0);
  expect(files.chunks).toEqual([]);
}

function expectThroughTheHub(engine: TransferEngine) {
  expect(wayOf(engine)).toBe('hub');
  expect(files.onlyUpload().content).toEqual(content);
  expect(files.onlyUpload().wanted).toMatchObject({ recipientId: 'desk-1', keepSeconds: 3_600 });
  expect(files.onlyUpload().key).toBe(computer.keys[0]);
  expect(textOf(engine)).toBe(
    'On the hub, because desk could not be reached directly. desk takes it from there.',
  );
}

describe('a computer that can be reached', () => {
  test('a key that is known before goes with the file on both ways', async () => {
    const { engine } = startEngine(hub);
    const film = await pickFile('holiday.mp4', content);
    computer.beforeIntroduction = () => problem(503, {});
    await engine.upload(film, 3_600, desk, { key: 'request-0001' });
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
    expect(files.onlyUpload().key).toBe('request-0001');
  });

  test('gets the file straight, and the hub sees none of it', async () => {
    const { engine, told } = await send();
    await until(inPhase(engine, 'finished'));
    expectOnlyStraight();
    expect(computer.chunks).toEqual([0, 10_000, 20_000, 30_000, 40_000]);
    expect(textOf(engine)).toBe('Arrived on desk. It was sent directly.');
    expect(told.uploaded).toHaveBeenCalledWith(expect.objectContaining({ way: 'direct' }));
    expect(localCopies()).toEqual([]);
    expect(savedTransfers()).toEqual([]);
  });

  test('is named while the file is on its way', async () => {
    const gate = createGate();
    computer.beforeAppend = async ({ headers }) => {
      if (headers.get('upload-offset') === '10000') await gate.pass();
      return undefined;
    };
    const { engine } = await send();
    await until(() => computer.chunks.length === 2);
    expect(textOf(engine)).toBe('Sending straight to desk, 10 KB of 50 KB');
    gate.open();
    await until(inPhase(engine, 'finished'));
  });

  test('keeps what arrived when the connection breaks for a moment', async () => {
    let broken = 0;
    computer.afterAppend = ({ headers }) => {
      if (headers.get('upload-offset') !== '20000' || broken > 0) return undefined;
      broken += 1;
      throw new TypeError('Network request failed');
    };
    const { engine } = await send();
    await until(inPhase(engine, 'finished'));
    expect(broken).toBe(1);
    expectOnlyStraight();
    expect(computer.chunks).toEqual([0, 10_000, 20_000, 30_000, 40_000]);
  });

  test('is not sent the file twice when its last answer is lost', async () => {
    computer.afterAppend = ({ headers }) => {
      if (headers.get('upload-offset') !== '40000') return undefined;
      throw new TypeError('Network request failed');
    };
    const { engine } = await send();
    await until(inPhase(engine, 'finished'));
    expectOnlyStraight();
    expect(wayOf(engine)).toBe('direct');
  });

  test('continues after a pause where it stopped, with the same key', async () => {
    const gate = createGate();
    computer.beforeAppend = async ({ headers }) => {
      if (headers.get('upload-offset') === '20000') await gate.pass();
      return undefined;
    };
    const { engine } = await send();
    await until(() => computer.chunks.length === 3);
    engine.pause(onlyTransfer(engine).record.id);
    await settle(10_000);
    expect(phaseOf(engine)).toBe('paused');
    gate.open();
    computer.beforeAppend = () => undefined;
    engine.resume(onlyTransfer(engine).record.id);
    await until(inPhase(engine, 'finished'));
    expectOnlyStraight();
    expect(new Set(computer.keys).size).toBe(1);
    expect(computer.keys).toHaveLength(2);
  });

  test('continues when the app was closed in between', async () => {
    computer.beforeAppend = ({ headers }) =>
      headers.get('upload-offset') === '20000' ? new Promise(() => undefined) : undefined;
    const first = await send();
    await until(() => computer.chunks.length === 3);
    first.engine.stop();
    await settle(100);
    computer.beforeAppend = () => undefined;
    const { engine } = startEngine(hub);
    await until(inPhase(engine, 'finished'));
    expectOnlyStraight();
    expect(computer.chunks.slice(3)).toEqual([20_000, 30_000, 40_000]);
  });

  test('is not asked for before the hub answers', async () => {
    hub.reachable = false;
    const { engine } = await send();
    await until(inPhase(engine, 'waiting'));
    await settle(60_000);
    expect(phaseOf(engine)).toBe('waiting');
    hub.reachable = true;
    engine.wake();
    await until(inPhase(engine, 'finished'));
    expectOnlyStraight();
  });
});

describe('a connection that is away for a while', () => {
  async function loseAfterTwoChunks() {
    computer.beforeAppend = ({ headers }) => {
      if (headers.get('upload-offset') !== '20000') return undefined;
      computer.beforeAppend = () => undefined;
      computer.address.reachable = false;
      hub.reachable = false;
      throw new TypeError('Network request failed');
    };
    const started = await send();
    await until(inPhase(started.engine, 'waiting'));
    return started;
  }

  test('does not send a file over the hub that was on its straight way', async () => {
    const { engine } = await loseAfterTwoChunks();
    await settle(20 * 60_000);
    expect(textOf(engine)).toMatch(/^Waiting for the connection to desk, 20 KB/);
    computer.address.reachable = true;
    hub.reachable = true;
    engine.wake();
    await until(inPhase(engine, 'finished'));
    expectOnlyStraight();
    expect(computer.chunks.slice(-3)).toEqual([20_000, 30_000, 40_000]);
    expect(new Set(computer.keys).size).toBe(1);
  });

  test('waits up to ten minutes for a computer that has a part of the file', async () => {
    const { engine } = await loseAfterTwoChunks();
    hub.reachable = true;
    computer.beforeIntroduction = () => problem(503);
    engine.wake();
    await settle(9 * 60_000);
    expect(files.uploads.size).toBe(0);
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
  });

  test('takes the hub at once when the owner says so', async () => {
    const { engine } = await loseAfterTwoChunks();
    hub.reachable = true;
    computer.beforeIntroduction = () => problem(503);
    engine.takeTheHub(onlyTransfer(engine).record.id);
    await until(inPhase(engine, 'finished'), 5_000);
    expectThroughTheHub(engine);
  });
});

describe('a computer that cannot be reached', () => {
  test.each([
    ['the hub cannot introduce it', () => (computer.beforeIntroduction = () => problem(503))],
    ['an old hub does not know how', () => (computer.beforeIntroduction = () => problem(404))],
    ['nothing answers at its address', () => (computer.address.reachable = false)],
    ['it refuses the chunk', () => (computer.beforeAppend = () => problem(500))],
    ['it is full', () => (computer.beforeAppend = () => problem(507))],
  ])('leaves the file on the hub when %s', async (_, prepare) => {
    prepare();
    const { engine, told } = await send();
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
    expect(computer.stored).toEqual([]);
    expect(told.uploaded).toHaveBeenCalledTimes(1);
  });

  test('is given up soon when it does not answer', async () => {
    computer.address.respond('get', '/uploads/{uploadId}', () => new Promise(() => undefined));
    const { engine } = await send();
    await until(() => hub.countOf('post', '/uploads') === 1, 8_000);
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
  });

  test('is given up when it goes away in the middle', async () => {
    computer.beforeAppend = ({ headers }) => {
      if (headers.get('upload-offset') === '20000') computer.address.reachable = false;
      return undefined;
    };
    const { engine } = await send();
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
    expect(files.chunks[0]?.offset).toBe(0);
  });

  test('never gets a byte when something else answers at its address', async () => {
    computer.address.respond('get', '/uploads/{uploadId}', () => {
      const answer = { id: 'x', sizeBytes: 50_000, receivedBytes: 0, maxChunkBytes: 10_000 };
      return new Response(JSON.stringify(answer), {
        status: 200,
        headers: { 'content-type': 'application/json', 'Upload-Receiver': 'a guess' },
      });
    });
    const { engine } = await send();
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
    expect(computer.chunks).toEqual([]);
  });

  test('is given up soon when it says that nothing arrives', async () => {
    computer.beforeAppend = () =>
      new Response(null, { status: 204, headers: { 'Upload-Offset': '0' } });
    const { engine } = await send();
    await until(inPhase(engine, 'finished'), 8_000);
    expectThroughTheHub(engine);
    expect(computer.chunks).toEqual([0]);
  });

  test('is given up soon when it keeps losing what arrived', async () => {
    computer.beforeAppend = ({ headers }) => {
      if (headers.get('upload-offset') !== '10000' || !computer.expected) return undefined;
      computer.expected.content = new Uint8Array(0);
      return problem(409, {}, { 'Upload-Offset': '0' });
    };
    const { engine } = await send();
    await until(inPhase(engine, 'finished'), 8_000);
    expectThroughTheHub(engine);
    expect(computer.chunks).toEqual([0, 10_000, 0, 10_000, 0, 10_000]);
  });

  test('cannot send its requests somewhere else', async () => {
    const options: (RequestInit | undefined)[] = [];
    const { fetch } = computer.address;
    Object.assign(computer.address, {
      fetch: (request: Request, init?: RequestInit) => {
        options.push(init);
        return fetch(request, init);
      },
    });
    computer.afterAppend = ({ headers }) =>
      headers.get('upload-offset') === '10000' ? new Promise(() => undefined) : undefined;
    const { engine } = await send();
    await until(() => computer.chunks.length === 2);
    await engine.cancel(onlyTransfer(engine).record.id);
    const methods = computer.address.requests.map(({ method }) => method);
    expect(methods).toEqual(['GET', 'PATCH', 'PATCH', 'DELETE']);
    expect(new Set(options.map((init) => init?.redirect))).toEqual(new Set(['error']));
  });

  test('is known to the hub by the same key after the hub refused the file once', async () => {
    computer.afterAppend = ({ headers }) => {
      if (headers.get('upload-offset') !== '40000') return undefined;
      computer.address.reachable = false;
      throw new TypeError('Network request failed');
    };
    files.beforeCreate = () => problem(507);
    const { engine } = await send();
    await until(inPhase(engine, 'stopped'));
    expect(problemOf(engine)).toMatch(/The hub has no space/);
    files.beforeCreate = () => undefined;
    engine.resume(onlyTransfer(engine).record.id);
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
  });

  test('keeps its key when the hub lost the upload', async () => {
    computer.beforeIntroduction = () => problem(503);
    files.beforeAppend = () => {
      files.uploads.clear();
      files.beforeAppend = () => undefined;
      return undefined;
    };
    const { engine } = await send();
    await until(inPhase(engine, 'stopped'));
    computer.beforeIntroduction = () => undefined;
    engine.resume(onlyTransfer(engine).record.id);
    await until(inPhase(engine, 'finished'));
    expect(computer.stored).toEqual([content]);
    expect(new Set(computer.keys).size).toBe(1);
  });

  test('gets an empty file through the hub', async () => {
    const { engine } = await send(new Uint8Array(0));
    await until(inPhase(engine, 'finished'));
    expect(computer.keys).toEqual([]);
    expect(files.onlyUpload().wanted).toMatchObject({ recipientId: 'desk-1', sizeBytes: 0 });
  });

  test('is not tried again once the hub has a part', async () => {
    computer.beforeIntroduction = () => problem(503);
    files.beforeAppend = () => problem(507);
    const { engine } = await send();
    await until(inPhase(engine, 'stopped'));
    expect(problemOf(engine)).toMatch(/The hub has no space/);
    computer.beforeIntroduction = () => undefined;
    files.beforeAppend = () => undefined;
    engine.resume(onlyTransfer(engine).record.id);
    await until(inPhase(engine, 'finished'));
    expectThroughTheHub(engine);
    expect(computer.keys).toHaveLength(1);
  });
});

describe('stopping', () => {
  const stopAtTheSecondChunk = async () => {
    computer.beforeAppend = ({ headers }) =>
      headers.get('upload-offset') === '10000' ? new Promise(() => undefined) : undefined;
    const started = await send();
    await until(() => computer.chunks.length === 2);
    return started;
  };

  test('throws away what the computer has', async () => {
    const { engine, told } = await stopAtTheSecondChunk();
    await engine.cancel(onlyTransfer(engine).record.id);
    expect(phaseOf(engine)).toBe('none');
    expect(computer.expected).toBeUndefined();
    expect(savedTransfers()).toEqual([]);
    expect(told.tooLate).not.toHaveBeenCalled();
    expect(hub.countOf('post', '/uploads')).toBe(0);
  });

  test('says so when the file had already arrived', async () => {
    computer.afterAppend = ({ headers }) =>
      headers.get('upload-offset') === '40000' ? new Promise(() => undefined) : undefined;
    const { engine, told } = await send();
    await until(() => computer.stored.length === 1);
    await engine.cancel(onlyTransfer(engine).record.id);
    expect(told.tooLate).toHaveBeenCalledWith('holiday.mp4');
  });

  test('does not wait for a computer that went away', async () => {
    const { engine } = await stopAtTheSecondChunk();
    computer.address.reachable = false;
    await engine.cancel(onlyTransfer(engine).record.id);
    expect(savedTransfers()).toEqual([]);
    expect(phaseOf(engine)).toBe('none');
  });
});

test('a sent file can be dismissed and does not start again', async () => {
  const { engine } = await send();
  await until(inPhase(engine, 'finished'));
  engine.stop();
  engine.start();
  await settle(1_000);
  expect(phaseOf(engine)).toBe('finished');
  expect(computer.keys).toHaveLength(1);
  await engine.cancel(onlyTransfer(engine).record.id);
  expect(phaseOf(engine)).toBe('none');
  expect(computer.keys).toHaveLength(1);
});
