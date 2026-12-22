import { getDocumentAsync, type DocumentPickerAsset } from 'expo-document-picker';
import { Directory, File, FileMode, Paths } from 'expo-file-system';

import { digestOf } from './digest';
import { UnreadableFileError, type ChosenFile, type UploadSource } from './types';

type ChooseOptions = { readonly multiple: boolean };

const uploads = () => new Directory(Paths.cache, 'uploads');
const keptCopy = (transferId: string) => new File(uploads(), transferId);

function chosenFrom({ uri, name, mimeType }: DocumentPickerAsset): ChosenFile {
  return {
    name,
    mediaType: mimeType,
    sizeBytes: new File(uri).size,
    keep: async (transferId) => {
      uploads().create({ intermediates: true, idempotent: true });
      await new File(uri).move(keptCopy(transferId), { overwrite: true });
    },
    discard: () => {
      const picked = new File(uri);
      if (picked.exists) picked.delete();
    },
  };
}

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const { assets } = await getDocumentAsync({ multiple, copyToCacheDirectory: true });
  return (assets ?? []).map(chosenFrom);
}

function readPiece(file: File, start: number, end: number): Uint8Array<ArrayBuffer> {
  try {
    const handle = file.open(FileMode.ReadOnly);
    try {
      handle.offset = start;
      return handle.readBytes(end - start);
    } finally {
      handle.close();
    }
  } catch (cause) {
    throw new UnreadableFileError(cause);
  }
}

export function findSource(transferId: string): UploadSource | undefined {
  const file = keptCopy(transferId);
  if (!file.exists) return undefined;
  return {
    read: (start, end) =>
      new Promise((resolve) => {
        resolve(readPiece(file, start, end));
      }),
    digest: (options) => digestOf(file, options),
  };
}

export function dropSource(transferId: string): void {
  const file = keptCopy(transferId);
  if (file.exists) file.delete();
}

export function dropUnknownSources(knownIds: ReadonlySet<string>): void {
  const folder = uploads();
  if (!folder.exists) return;
  for (const { name } of folder.list()) {
    if (!knownIds.has(name)) dropSource(name);
  }
}
