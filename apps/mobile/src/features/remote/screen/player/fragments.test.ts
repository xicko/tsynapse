import { beginning, fragment } from './fragments';
import { readConfiguration, unitsOf, withLengths } from './h264';

const sps = [0x67, 0x64, 0x00, 0x20, 0xac];
const pps = [0x68, 0xee, 0x3c];
const stream = Uint8Array.from([0, 0, 0, 1, ...sps, 0, 0, 0, 1, ...pps]);

function boxesIn(bytes: Uint8Array): Record<string, Uint8Array> {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.length);
  const boxes: Record<string, Uint8Array> = {};
  let at = 0;
  while (at < bytes.length) {
    const length = view.getUint32(at);
    const name = String.fromCharCode(...bytes.subarray(at + 4, at + 8));
    boxes[name] = bytes.subarray(at + 8, at + length);
    at += length;
  }
  expect(at).toBe(bytes.length);
  return boxes;
}

const inside = (bytes: Uint8Array, ...path: readonly string[]) =>
  path.reduce((outer, name) => boxesIn(outer)[name] ?? new Uint8Array(), bytes);

test('a stream of units is split and sized', () => {
  expect(unitsOf(stream).map((unit) => Array.from(unit))).toEqual([sps, pps]);
  expect(Array.from(withLengths(stream))).toEqual([0, 0, 0, 5, ...sps, 0, 0, 0, 3, ...pps]);
  expect(readConfiguration(stream)?.codec).toBe('avc1.640020');
  expect(readConfiguration(stream.subarray(0, 9))).toBeUndefined();
  expect(unitsOf(Uint8Array.of(1, 2, 3))).toEqual([]);
});

test('the beginning says how large the picture is and how to decode it', () => {
  const configuration = readConfiguration(stream);
  if (!configuration) throw new Error('no configuration');
  const start = beginning(configuration, 576, 1280);
  expect(Object.keys(boxesIn(start))).toEqual(['ftyp', 'moov']);
  const described = inside(start, 'moov', 'trak', 'mdia', 'minf', 'stbl', 'stsd');
  const sample = boxesIn(described.subarray(8))['avc1'] ?? new Uint8Array();
  expect(Array.from(sample.subarray(24, 28))).toEqual([2, 0x40, 5, 0]);
  const details = boxesIn(sample.subarray(78))['avcC'] ?? new Uint8Array();
  expect(Array.from(details)).toEqual([
    ...[1, 0x64, 0x00, 0x20, 0xff, 0xe1, 0, sps.length],
    ...sps,
    ...[1, 0, pps.length],
    ...pps,
  ]);
});

test('a fragment carries one picture at its time', () => {
  const data = Uint8Array.of(1, 2, 3, 4, 5);
  const part = fragment(7, { data, at: 0x1_0000_0010, duration: 300, isKey: true });
  expect(Object.keys(boxesIn(part))).toEqual(['moof', 'mdat']);
  expect(Array.from(boxesIn(part)['mdat'] ?? [])).toEqual(Array.from(data));
  expect(Array.from(inside(part, 'moof', 'mfhd'))).toEqual([0, 0, 0, 0, 0, 0, 0, 7]);
  expect(Array.from(inside(part, 'moof', 'traf', 'tfdt'))).toEqual([
    ...[1, 0, 0, 0],
    ...[0, 0, 0, 1, 0, 0, 0, 0x10],
  ]);
  const run = inside(part, 'moof', 'traf', 'trun');
  const view = new DataView(run.buffer, run.byteOffset, run.length);
  expect(part[view.getUint32(8)]).toBe(1);
  expect(view.getUint32(12)).toBe(300);
  expect(view.getUint32(16)).toBe(data.length);
  expect(view.getUint32(20)).toBe(0x02000000);
});
