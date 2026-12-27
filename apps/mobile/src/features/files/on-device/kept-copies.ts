import { FileMode, type File } from 'expo-file-system';

import { createCopyFolder } from './copy-folder';
import { digestOf } from './digest';
import { UnreadableFileError, type UploadSource } from './types';

export const { copyOf, placeForCopy, dropCopy, dropUnknownCopies } = createCopyFolder('uploads', [
  'DocumentPicker',
]);

async function readPiece(file: File, start: number, end: number): Promise<Uint8Array<ArrayBuffer>> {
  try {
    const handle = file.open(FileMode.ReadOnly);
    try {
      handle.offset = start;
      return await handle.readBytes(end - start);
    } finally {
      handle.close();
    }
  } catch (cause) {
    throw new UnreadableFileError(cause);
  }
}

export function findCopy(transferId: string): UploadSource | undefined {
  const file = copyOf(transferId);
  if (!file.exists) return undefined;
  return {
    read: (start, end) => readPiece(file, start, end),
    digest: (options) => digestOf(file, options),
  };
}
