import { followTouches } from './touches';
import { followTyping } from './typing';

const hex = (bytes: Uint8Array) =>
  Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join(' ');

function createSurface() {
  const surface = document.createElement('div');
  surface.setPointerCapture = () => undefined;
  surface.getBoundingClientRect = () =>
    ({ left: 100, top: 50, width: 288, height: 640 }) as unknown as DOMRect;
  document.body.append(surface);
  return surface;
}

function point(
  surface: HTMLElement,
  name: string,
  place: { x?: number; y?: number; id?: number; button?: number; kind?: string },
) {
  const { x = 0, y = 0, id = 1, button = 0, kind = 'touch' } = place;
  const event = new MouseEvent(name, { clientX: x, clientY: y, button, bubbles: true });
  Object.assign(event, { pointerId: id, pointerType: kind });
  surface.dispatchEvent(event);
}

const summary = (message: Uint8Array) => {
  const view = new DataView(message.buffer);
  return [message[1], view.getUint32(6), view.getInt32(10), view.getInt32(14)];
};

test('fingers and the mouse touch the phone where the picture is', () => {
  jest.useFakeTimers();
  const sent: Uint8Array[] = [];
  const surface = createSurface();
  const stop = followTouches(
    surface,
    () => ({ width: 576, height: 1280 }),
    (message) => sent.push(message),
  );
  point(surface, 'pointerdown', { x: 200, y: 150, id: 7 });
  point(surface, 'pointerdown', { x: 100, y: 50, id: 9 });
  point(surface, 'pointermove', { x: 210, y: 150, id: 7 });
  point(surface, 'pointermove', { x: 220, y: 150, id: 7 });
  expect(sent.map(summary)).toEqual([
    [0, 0, 200, 200],
    [0, 1, 0, 0],
  ]);
  jest.advanceTimersByTime(20);
  expect(summary(sent.at(-1) ?? new Uint8Array(32))).toEqual([2, 0, 240, 200]);
  point(surface, 'pointerup', { x: 220, y: 150, id: 7 });
  expect(summary(sent.at(-1) ?? new Uint8Array(32))).toEqual([1, 0, 240, 200]);
  point(surface, 'pointerdown', { button: 2, kind: 'mouse' });
  expect(sent.slice(-2).map(hex)).toEqual([
    '00 00 00 00 00 04 00 00 00 00 00 00 00 00',
    '00 01 00 00 00 04 00 00 00 00 00 00 00 00',
  ]);
  stop();
  expect(summary(sent.at(-1) ?? new Uint8Array(32))).toEqual([1, 1, 0, 0]);
  jest.useRealTimers();
});

describe('typing', () => {
  const sent: Uint8Array[] = [];
  let typing: ReturnType<typeof followTyping>;

  beforeEach(() => {
    jest.useFakeTimers();
    sent.length = 0;
    const host = document.createElement('div');
    document.body.append(host);
    typing = followTyping(host, 'Screen of phone', (message) => sent.push(message));
    typing.field.focus();
  });
  afterEach(() => {
    typing.stop();
    jest.useRealTimers();
  });

  function enter(text: string) {
    const { field } = typing;
    field.dispatchEvent(new InputEvent('beforeinput', { data: text, inputType: 'insertText' }));
    field.value += text;
    field.dispatchEvent(new InputEvent('input', { data: text, inputType: 'insertText' }));
  }

  test('text and keys arrive in the order they were typed', () => {
    enter('h');
    enter('i');
    typing.field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    typing.field.dispatchEvent(new KeyboardEvent('keyup', { key: 'Enter' }));
    expect(sent.map(hex)).toEqual([
      '01 00 00 00 01 68',
      '01 00 00 00 01 69',
      '00 00 00 00 00 42 00 00 00 00 00 00 00 00',
      '00 01 00 00 00 42 00 00 00 00 00 00 00 00',
    ]);
  });

  test('a key waits for the letters before it', () => {
    enter('с');
    enter('а');
    typing.field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    jest.advanceTimersByTime(500);
    expect(sent.map(([kind]) => kind)).toEqual([9, 9]);
    jest.advanceTimersByTime(250);
    expect(sent.map(([kind]) => kind)).toEqual([9, 9, 0]);
  });

  test('letters that Android cannot type are pasted together', () => {
    enter('с');
    enter('а');
    enter('й');
    jest.advanceTimersByTime(499);
    expect(sent).toHaveLength(1);
    jest.advanceTimersByTime(1);
    expect(sent).toHaveLength(2);
    expect(new TextDecoder().decode(sent[1]?.subarray(14))).toBe('ай');
    jest.advanceTimersByTime(1_000);
    enter('a');
    expect(sent).toHaveLength(3);
  });

  test('a key that is still down when the focus leaves is let go', () => {
    typing.field.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown' }));
    typing.field.blur();
    expect(sent.map(([, action]) => action)).toEqual([0, 1]);
  });

  test('an erased letter is erased on the phone', () => {
    enter('a');
    const { field } = typing;
    field.dispatchEvent(new InputEvent('beforeinput', { inputType: 'deleteContentBackward' }));
    field.value = field.value.slice(0, -1);
    field.dispatchEvent(new InputEvent('input', { inputType: 'deleteContentBackward' }));
    expect(sent.slice(1).map(hex)).toEqual([
      '00 00 00 00 00 43 00 00 00 00 00 00 00 00',
      '00 01 00 00 00 43 00 00 00 00 00 00 00 00',
    ]);
  });
});
