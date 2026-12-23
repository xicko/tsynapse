import { getDocumentAsync } from 'expo-document-picker';

import { digestOf, readPiece } from './digest.web';
import type { NamedFile } from './dropped-files';
import { thumbnailOf } from './thumbnail.web';
import type { ChosenFile, UploadSource } from './types';

type ChooseOptions = { readonly multiple: boolean };

const chosen = new Map<string, File>();

export function chosenFrom(file: File, name = file.name): ChosenFile {
  return {
    name,
    mediaType: file.type || undefined,
    sizeBytes: file.size,
    keep: (transferId) => {
      chosen.set(transferId, file);
      return Promise.resolve();
    },
    discard: () => undefined,
  };
}

export const chosenAs = ({ file, name }: NamedFile) => chosenFrom(file, name);

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const { assets } = await getDocumentAsync({ multiple, base64: false });
  return (assets ?? []).flatMap(({ file, uri }) => {
    URL.revokeObjectURL(uri);
    return file ? [chosenFrom(file)] : [];
  });
}

export function findSource(transferId: string): UploadSource | undefined {
  const file = chosen.get(transferId);
  if (!file) return undefined;
  return {
    read: (start, end) => readPiece(file, start, end),
    digest: (options) => digestOf(file, options),
    thumbnail: () => thumbnailOf(file),
  };
}

export function dropSource(transferId: string): void {
  chosen.delete(transferId);
}

export function dropUnknownSources(knownIds: ReadonlySet<string>): void {
  for (const transferId of chosen.keys()) {
    if (!knownIds.has(transferId)) chosen.delete(transferId);
  }
}
