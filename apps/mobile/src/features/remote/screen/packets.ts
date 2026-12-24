const headerBytes = 12;
const sessionFlag = 0x80000000;
const configurationFlag = 0x40000000;
const keyFlag = 0x20000000;
const timeFlags = 0x1fffffff;
const highPart = 0x100000000;
const microseconds = 1000;

export type Picture = {
  readonly kind: 'picture';
  readonly isKey: boolean;
  readonly time: number;
  readonly data: Uint8Array;
};

export type Packet =
  | { readonly kind: 'size'; readonly width: number; readonly height: number }
  | { readonly kind: 'configuration'; readonly data: Uint8Array }
  | Picture;

export function readPacket(bytes: Uint8Array): Packet | undefined {
  if (bytes.length < headerBytes) return undefined;
  const view = new DataView(bytes.buffer, bytes.byteOffset, headerBytes);
  const flags = view.getUint32(0);
  if (flags & sessionFlag) {
    return { kind: 'size', width: view.getUint32(4), height: view.getUint32(8) };
  }
  const data = bytes.subarray(headerBytes);
  if (data.length !== view.getUint32(8)) return undefined;
  if (flags & configurationFlag) return { kind: 'configuration', data };
  return {
    kind: 'picture',
    isKey: (flags & keyFlag) !== 0,
    time: ((flags & timeFlags) * highPart + view.getUint32(4)) / microseconds,
    data,
  };
}
