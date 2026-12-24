import type { Bytes } from '@/features/terminals/connection/bytes';

const typeOf = { key: 0, text: 1, touch: 2, scroll: 3, back: 4, clipboard: 9, turn: 11 } as const;

const longestText = 300;
const longestClipboard = 100_000;
const fullPressure = 0xffff;
const scrollRange = 16;
const largestShare = 0x7fff;

export const actions = { down: 0, up: 1, move: 2 } as const;

export const keyCodes = {
  home: 3,
  back: 4,
  up: 19,
  down: 20,
  left: 21,
  right: 22,
  volumeUp: 24,
  volumeDown: 25,
  power: 26,
  a: 29,
  tab: 61,
  enter: 66,
  erase: 67,
  pageUp: 92,
  pageDown: 93,
  escape: 111,
  deleteForward: 112,
  moveHome: 122,
  moveEnd: 123,
  recents: 187,
  cut: 277,
  copy: 278,
  paste: 279,
} as const;

export type KeyName = keyof typeof keyCodes;
export type Action = keyof typeof actions;

export const metaKeys = { none: 0, shift: 0x41, alt: 0x12, control: 0x3000 } as const;

export type Spot = {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
};

function message(length: number, write: (view: DataView, bytes: Bytes) => void): Bytes {
  const bytes = new Uint8Array(length);
  write(new DataView(bytes.buffer), bytes);
  return bytes;
}

function writeSpot(view: DataView, start: number, { x, y, width, height }: Spot) {
  view.setInt32(start, Math.max(0, Math.min(width - 1, Math.round(x))));
  view.setInt32(start + 4, Math.max(0, Math.min(height - 1, Math.round(y))));
  view.setUint16(start + 8, width);
  view.setUint16(start + 10, height);
}

export function touch(action: Action, finger: number, spot: Spot): Bytes {
  return message(32, (view) => {
    view.setUint8(0, typeOf.touch);
    view.setUint8(1, actions[action]);
    view.setUint32(6, finger);
    writeSpot(view, 10, spot);
    view.setUint16(22, action === 'up' ? 0 : fullPressure);
  });
}

function share(steps: number): number {
  const part = Math.max(-1, Math.min(1, steps / scrollRange));
  return Math.round(part * largestShare);
}

export function scroll(spot: Spot, across: number, down: number): Bytes {
  return message(21, (view) => {
    view.setUint8(0, typeOf.scroll);
    writeSpot(view, 1, spot);
    view.setInt16(13, share(across));
    view.setInt16(15, share(down));
  });
}

export function key(name: KeyName, action: 'down' | 'up', meta = 0, repeat = 0): Bytes {
  return message(14, (view) => {
    view.setUint8(0, typeOf.key);
    view.setUint8(1, actions[action]);
    view.setInt32(2, keyCodes[name]);
    view.setInt32(6, repeat);
    view.setInt32(10, meta);
  });
}

export function press(name: KeyName, meta = 0): readonly Bytes[] {
  return [key(name, 'down', meta), key(name, 'up', meta)];
}

export function backOrWake(): readonly Bytes[] {
  return [actions.down, actions.up].map((action) => Uint8Array.of(typeOf.back, action));
}

export function turn(): Bytes {
  return Uint8Array.of(typeOf.turn);
}

export function paste(text: string): Bytes | undefined {
  const content = new TextEncoder().encode(text);
  if (content.length === 0 || content.length > longestClipboard) return undefined;
  return message(14 + content.length, (view, bytes) => {
    view.setUint8(0, typeOf.clipboard);
    view.setUint8(9, 1);
    view.setUint32(10, content.length);
    bytes.set(content, 14);
  });
}

const isPlain = (text: string) => /^[\x20-\x7e]*$/.test(text);

export function type(text: string): readonly Bytes[] {
  if (text === '') return [];
  if (!isPlain(text)) {
    const pasted = paste(text);
    return pasted ? [pasted] : [];
  }
  const parts: Bytes[] = [];
  for (let start = 0; start < text.length; start += longestText) {
    const content = new TextEncoder().encode(text.slice(start, start + longestText));
    parts.push(
      message(5 + content.length, (view, bytes) => {
        view.setUint8(0, typeOf.text);
        view.setUint32(1, content.length);
        bytes.set(content, 5);
      }),
    );
  }
  return parts;
}
