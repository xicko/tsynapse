import type { Picture } from '../packets';

import { createSourcePlayer } from './source-player';

const configuration = Uint8Array.from([
  ...[0, 0, 0, 1, 0x67, 0x64, 0x00, 0x20, 0xac],
  ...[0, 0, 0, 1, 0x68, 0xee, 0x3c],
]);

class FakeBuffer extends EventTarget {
  mode = '';
  updating = false;
  start = 0;
  end = 0;
  removed: number[] = [];
  appended = 0;
  readonly buffered = { length: 1, start: () => this.start, end: () => this.end };
  appendBuffer() {
    this.appended += 1;
    this.finish();
  }
  changeType() {
    this.finish();
  }
  remove(_: number, end: number) {
    this.start = end;
    this.removed.push(end);
    this.finish();
  }
  private finish() {
    this.dispatchEvent(new Event('updateend'));
  }
}

class FakeSource extends EventTarget {
  static last: FakeSource | undefined;
  readyState = 'closed';
  duration = 0;
  readonly buffer = new FakeBuffer();
  addSourceBuffer = jest.fn(() => this.buffer);
  constructor() {
    super();
    FakeSource.last = this;
  }
}

function createRig() {
  const events = {
    onShown: jest.fn(),
    onBroken: jest.fn(),
    onSlow: jest.fn(),
    onStale: jest.fn(),
  };
  const player = createSourcePlayer(events);
  const video = player.element as HTMLVideoElement;
  let clock = 0;
  Object.defineProperty(video, 'currentTime', { get: () => clock });
  const source = FakeSource.last;
  if (!source) throw new Error('no source');
  const open = () => {
    source.readyState = 'open';
    source.dispatchEvent(new Event('sourceopen'));
  };
  const show = (seconds: number, isKey: boolean) => {
    clock = seconds;
    const picture: Picture = {
      kind: 'picture',
      isKey,
      time: seconds * 1000,
      data: Uint8Array.of(0, 0, 0, 1, 9),
    };
    player.show(picture);
  };
  player.show({ kind: 'size', width: 576, height: 1280 });
  player.show({ kind: 'configuration', data: configuration });
  return { player, source, open, show, events, buffer: source.buffer };
}

beforeEach(() => {
  Object.assign(globalThis, { MediaSource: FakeSource });
  Object.assign(URL, { createObjectURL: () => 'blob:screen', revokeObjectURL: jest.fn() });
  jest.spyOn(HTMLMediaElement.prototype, 'play').mockResolvedValue();
  jest.spyOn(HTMLMediaElement.prototype, 'load').mockReturnValue();
});
afterEach(() => jest.restoreAllMocks());

test('pictures wait for the first full one and for the source', () => {
  const { source, open, show, buffer } = createRig();
  show(0, false);
  show(0.1, true);
  show(0.2, false);
  expect(source.addSourceBuffer).not.toHaveBeenCalled();
  open();
  expect(source.addSourceBuffer).toHaveBeenCalledWith('video/mp4; codecs="avc1.640020"');
  expect(buffer.appended).toBe(3);
});

test('only what lies before a full picture is forgotten, or nothing after it could be shown', () => {
  const { open, show, buffer, events } = createRig();
  open();
  show(0, true);
  for (let second = 1; second < 30; second += 1) show(second, second === 12);
  expect(buffer.removed).toHaveLength(1);
  expect(buffer.removed[0]).toBeGreaterThan(12);
  expect(buffer.removed[0]).toBeLessThan(12.01);
  expect(events.onStale).not.toHaveBeenCalled();
});

test('a full picture is asked for once when none came for a minute', () => {
  const { open, show, buffer, events } = createRig();
  open();
  show(0, true);
  for (let second = 1; second < 80; second += 1) show(second, false);
  expect(events.onStale).toHaveBeenCalledTimes(1);
  expect(buffer.removed).toEqual([]);
});

test.each([
  { name: 'NotAllowedError', told: 1 },
  { name: 'AbortError', told: 0 },
])('a video that does not play because of $name is told $told times', async ({ name, told }) => {
  jest.spyOn(HTMLMediaElement.prototype, 'play').mockRejectedValue(new DOMException('no', name));
  const { open, show, events } = createRig();
  open();
  show(0, true);
  await Promise.resolve();
  await Promise.resolve();
  expect(events.onBroken).toHaveBeenCalledTimes(told);
});

test('a source that refuses a picture is replaced', () => {
  const { player, open, show, buffer, events } = createRig();
  open();
  buffer.appendBuffer = () => {
    throw new Error('quota');
  };
  show(0, true);
  expect(events.onBroken).toHaveBeenCalledTimes(1);
  player.dispose();
});
