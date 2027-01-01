import type { Picture } from '@/features/remote/screen/packets';

const headBytes = 8;
const highPart = 0x100000000;

export function readPicture(bytes: Uint8Array): Picture | undefined {
  if (bytes.length <= headBytes) return undefined;
  const view = new DataView(bytes.buffer, bytes.byteOffset, headBytes);
  return {
    kind: 'picture',
    isKey: false,
    time: view.getUint32(0) * highPart + view.getUint32(4),
    data: bytes.subarray(headBytes),
  };
}
