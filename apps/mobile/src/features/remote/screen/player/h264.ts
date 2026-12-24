const spsType = 7;
const ppsType = 8;
const typeMask = 0x1f;
const lengthBytes = 4;

export type Configuration = {
  readonly sps: Uint8Array;
  readonly pps: Uint8Array;
  readonly codec: string;
};

export function unitsOf(stream: Uint8Array): readonly Uint8Array[] {
  const units: Uint8Array[] = [];
  let start = -1;
  for (let index = 0; index + 2 < stream.length; index += 1) {
    if (stream[index] !== 0 || stream[index + 1] !== 0 || stream[index + 2] !== 1) continue;
    if (start >= 0) units.push(stream.subarray(start, stream[index - 1] === 0 ? index - 1 : index));
    start = index + 3;
    index += 2;
  }
  if (start >= 0 && start < stream.length) units.push(stream.subarray(start));
  return units;
}

export function withLengths(stream: Uint8Array): Uint8Array {
  const units = unitsOf(stream);
  const sized = new Uint8Array(units.reduce((sum, { length }) => sum + lengthBytes + length, 0));
  const view = new DataView(sized.buffer);
  let at = 0;
  for (const unit of units) {
    view.setUint32(at, unit.length);
    sized.set(unit, at + lengthBytes);
    at += lengthBytes + unit.length;
  }
  return sized;
}

export function readConfiguration(stream: Uint8Array): Configuration | undefined {
  const units = unitsOf(stream);
  const find = (type: number) => units.find(([first = 0]) => (first & typeMask) === type);
  const sps = find(spsType);
  const pps = find(ppsType);
  if (!sps || !pps || sps.length < 4) return undefined;
  const profile = Array.from(sps.subarray(1, 4), (byte) => byte.toString(16).padStart(2, '0'));
  return { sps, pps, codec: `avc1.${profile.join('')}` };
}
