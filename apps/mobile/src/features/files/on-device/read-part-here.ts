import { File, FileMode } from 'expo-file-system';

export async function readPartHere(
  address: string,
  begin: number,
  end: number,
): Promise<ArrayBuffer> {
  const handle = new File(address).open(FileMode.ReadOnly);
  try {
    handle.offset = begin;
    const { buffer, byteOffset, byteLength } = await handle.readBytes(end - begin);
    return buffer.slice(byteOffset, byteOffset + byteLength);
  } finally {
    handle.close();
  }
}
