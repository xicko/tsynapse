import type { Configuration } from './h264';

type Bytes = Uint8Array | readonly number[];

export const timescale = 1000;

const headerBytes = 8;
const undetermined = 0x55c4;
const resolution = 0x48;
const fixedOne = 0x10000;
const highPart = 0x100000000;
const keyFlags = 0x02000000;
const dependentFlags = 0x01010000;

const u16 = (value: number) => [(value >>> 8) & 255, value & 255];
const u32 = (value: number) => [...u16(value >>> 16), ...u16(value)];
const zeros = (count: number) => Array.from({ length: count }, () => 0);
const characters = (text: string) => Array.from(text, (character) => character.charCodeAt(0));

export function joined(parts: readonly Bytes[]): Uint8Array<ArrayBuffer> {
  const whole = new Uint8Array(parts.reduce((sum, { length }) => sum + length, 0));
  let at = 0;
  for (const part of parts) {
    whole.set(part, at);
    at += part.length;
  }
  return whole;
}

function box(name: string, ...parts: readonly Bytes[]): Uint8Array<ArrayBuffer> {
  const content = joined(parts);
  return joined([u32(content.length + headerBytes), characters(name), content]);
}

const matrix = [fixedOne, 0, 0, 0, fixedOne, 0, 0, 0, 0x40000000].flatMap(u32);

function sampleTable({ sps, pps }: Configuration, width: number, height: number) {
  const profile = Array.from(sps.subarray(1, 4));
  const avcC = box(
    'avcC',
    [1, ...profile, 0xff, 0xe1, ...u16(sps.length)],
    sps,
    [1, ...u16(pps.length)],
    pps,
  );
  const size = [...u16(width), ...u16(height)];
  const avc1 = box(
    'avc1',
    [...zeros(6), 0, 1, ...zeros(16), ...size],
    [...u32(resolution * fixedOne), ...u32(resolution * fixedOne), ...zeros(4), 0, 1],
    [...zeros(32), 0, 0x18, 0xff, 0xff],
    avcC,
  );
  return box(
    'stbl',
    box('stsd', zeros(4), u32(1), avc1),
    box('stts', zeros(8)),
    box('stsc', zeros(8)),
    box('stsz', zeros(12)),
    box('stco', zeros(8)),
  );
}

export function beginning(configuration: Configuration, width: number, height: number) {
  const minf = box(
    'minf',
    box('vmhd', u32(1), zeros(8)),
    box('dinf', box('dref', zeros(4), u32(1), box('url ', u32(1)))),
    sampleTable(configuration, width, height),
  );
  const mdia = box(
    'mdia',
    box('mdhd', zeros(12), u32(timescale), zeros(4), u16(undetermined), zeros(2)),
    box('hdlr', zeros(8), characters('vide'), zeros(12), characters('screen'), [0]),
    minf,
  );
  const tkhd = box(
    'tkhd',
    [...u32(3), ...zeros(8), ...u32(1), ...zeros(24), ...matrix],
    [...u32(width * fixedOne), ...u32(height * fixedOne)],
  );
  const mvhd = box(
    'mvhd',
    [...zeros(12), ...u32(timescale), ...zeros(4), ...u32(fixedOne), ...u16(0x100), ...zeros(10)],
    [...matrix, ...zeros(24), ...u32(2)],
  );
  const mvex = box('mvex', box('trex', zeros(4), u32(1), u32(1), zeros(12)));
  const brands = ['iso5', 'iso6', 'avc1', 'mp41'].map(characters);
  return joined([
    box('ftyp', characters('iso5'), u32(1), ...brands),
    box('moov', mvhd, box('trak', tkhd, mdia), mvex),
  ]);
}

export type Sample = {
  readonly data: Uint8Array;
  readonly at: number;
  readonly duration: number;
  readonly isKey: boolean;
};

export function fragment(sequence: number, { data, at, duration, isKey }: Sample) {
  const write = (dataStart: number) =>
    box(
      'moof',
      box('mfhd', zeros(4), u32(sequence)),
      box(
        'traf',
        box('tfhd', u32(0x020000), u32(1)),
        box('tfdt', u32(fixedOne * 0x100), u32(Math.floor(at / highPart)), u32(at >>> 0)),
        box(
          'trun',
          [...u32(0x000701), ...u32(1), ...u32(dataStart), ...u32(duration)],
          [...u32(data.length), ...u32(isKey ? keyFlags : dependentFlags)],
        ),
      ),
    );
  const head = write(write(0).length + headerBytes);
  return joined([head, u32(data.length + headerBytes), characters('mdat'), data]);
}
