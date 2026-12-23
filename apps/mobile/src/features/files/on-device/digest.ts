import { throwIfAborted } from './aborted';
import { openDigest, type NativeDigest } from './native-digest';
import { UnreadableFileError, type DigestOptions } from './types';

const pieceSize = 8 << 20;

type FileToRead = { readonly uri: string; readonly size: number };

function open(uri: string): NativeDigest {
  try {
    return openDigest(uri);
  } catch (cause) {
    throw new UnreadableFileError(cause);
  }
}

async function readNext(digest: NativeDigest, hashed: number): Promise<number> {
  const reached = await digest.next(pieceSize).catch((cause: unknown) => {
    throw new UnreadableFileError(cause);
  });
  if (reached === hashed) throw new UnreadableFileError();
  return reached;
}

export async function digestOf(
  { uri, size }: FileToRead,
  { signal, onProgress }: DigestOptions,
): Promise<string> {
  const digest = open(uri);
  try {
    let hashed = 0;
    while (hashed < size) {
      hashed = await readNext(digest, hashed);
      throwIfAborted(signal);
      onProgress(hashed);
    }
    return digest.finish();
  } finally {
    digest.close();
  }
}
