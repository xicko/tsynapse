import { Directory, File, FileMode, Paths } from 'expo-file-system';

import { digestOf } from './digest';
import { UnreadableFileError, type UploadSource } from './types';

const copies = () => new Directory(Paths.cache, 'uploads');
const leftByPicker = () => new Directory(Paths.cache, 'DocumentPicker');

export const copyOf = (transferId: string) => new File(copies(), transferId);

export function placeForCopy(transferId: string): File {
  copies().create({ intermediates: true, idempotent: true });
  return copyOf(transferId);
}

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

export function dropCopy(transferId: string): void {
  const file = copyOf(transferId);
  if (file.exists) file.delete();
}

export function dropUnknownCopies(knownIds: ReadonlySet<string>): void {
  if (leftByPicker().exists) leftByPicker().delete();
  const folder = copies();
  if (!folder.exists) return;
  for (const { name } of folder.list()) {
    if (!knownIds.has(name)) dropCopy(name);
  }
}
