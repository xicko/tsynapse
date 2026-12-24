import { backOrWake, key, metaKeys, paste, press, scroll, touch, turn, type } from './messages';
import { readPacket } from './packets';

const hex = (bytes: Uint8Array | undefined) =>
  Array.from(bytes ?? [], (byte) => byte.toString(16).padStart(2, '0')).join(' ');

const spot = { x: 260, y: 1026, width: 1080, height: 1920 };

test('messages are written the way the server of scrcpy reads them', () => {
  expect(hex(key('enter', 'up', metaKeys.shift, 5))).toBe(
    '00 01 00 00 00 42 00 00 00 05 00 00 00 41',
  );
  expect(hex(touch('down', 3, spot))).toBe(
    '02 00 00 00 00 00 00 00 00 03 00 00 01 04 00 00 04 02 04 38 07 80 ff ff 00 00 00 00 00 00 00 00',
  );
  expect(hex(touch('up', 3, spot)).slice(66, 71)).toBe('00 00');
  expect(hex(scroll(spot, 16, -16))).toBe(
    '03 00 00 01 04 00 00 04 02 04 38 07 80 7f ff 80 01 00 00 00 00',
  );
  expect(backOrWake().map(hex)).toEqual(['04 00', '04 01']);
  expect(hex(turn())).toBe('0b');
  expect(press('home').map(hex)).toEqual([
    '00 00 00 00 00 03 00 00 00 00 00 00 00 00',
    '00 01 00 00 00 03 00 00 00 00 00 00 00 00',
  ]);
});

test('a touch outside of the picture lands on its edge', () => {
  expect(hex(touch('move', 0, { ...spot, x: -5, y: 5000 })).slice(30, 53)).toBe(
    '00 00 00 00 00 00 07 7f',
  );
});

test('plain text is typed, and everything else is pasted', () => {
  expect(type('hi').map(hex)).toEqual(['01 00 00 00 02 68 69']);
  expect(type('a'.repeat(301)).map(({ length }) => length)).toEqual([305, 6]);
  expect(type('é').map(hex)).toEqual(['09 00 00 00 00 00 00 00 00 01 00 00 00 02 c3 a9']);
  expect(type('')).toEqual([]);
  expect(paste('я'.repeat(60_000))).toBeUndefined();
});

test('packets are read with their time', () => {
  const read = (...bytes: number[]) => readPacket(Uint8Array.from(bytes));
  const size = [0x80, 0, 0, 0, 0, 0, 2, 0x40, 0, 0, 5, 0];
  expect(read(...size)).toEqual({ kind: 'size', width: 576, height: 1280 });
  expect(read(0x40, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 9)).toEqual({
    kind: 'configuration',
    data: Uint8Array.of(9),
  });
  expect(read(0x20, 0, 0, 1, 0, 0, 3, 0xe8, 0, 0, 0, 1, 7)).toEqual({
    kind: 'picture',
    isKey: true,
    time: 4_294_968.296,
    data: Uint8Array.of(7),
  });
  expect(read(0, 0, 0, 0, 0, 0, 3, 0xe8, 0, 0, 0, 1, 7)).toMatchObject({ isKey: false, time: 1 });
  expect(read(1, 2)).toBeUndefined();
  expect(read(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 7)).toBeUndefined();
});
