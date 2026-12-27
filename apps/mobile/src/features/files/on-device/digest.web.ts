import { sha256 } from '@noble/hashes/sha2.js';
import { bytesToHex } from '@noble/hashes/utils.js';

import { throwIfAborted } from './aborted';
import { UnreadableFileError, type DigestOptions } from './types';

const pieceSize = 2 << 20;

export type Content = {
  readonly size: number;
  readonly read: (start: number, end: number) => Promise<ArrayBuffer>;
};

export async function readPiece(
  content: Content,
  start: number,
  end: number,
): Promise<Uint8Array<ArrayBuffer>> {
  try {
    return new Uint8Array(await content.read(start, end));
  } catch (cause) {
    throw new UnreadableFileError(cause);
  }
}

export async function digestOf(
  content: Content,
  { signal, onProgress }: DigestOptions,
): Promise<string> {
  const hash = sha256.create();
  for (let start = 0; start < content.size; start += pieceSize) {
    const end = Math.min(start + pieceSize, content.size);
    hash.update(await readPiece(content, start, end));
    throwIfAborted(signal);
    onProgress(end);
  }
  return bytesToHex(hash.digest());
}
