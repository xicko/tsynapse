import { getDocumentAsync } from 'expo-document-picker';

import { digestOf, readPiece } from './digest.web';
import { readFolder, type NamedFile } from './dropped-files';
import { thumbnailOf } from './thumbnail.web';
import type { ChooseFolder, ChosenFile, ChosenFolder, UploadSource } from './types';

type ChooseOptions = { readonly multiple: boolean };

const chosen = new Map<string, File>();

export function chosenFrom(file: File, name = file.name, folder?: string): ChosenFile {
  return {
    name,
    folder,
    mediaType: file.type || undefined,
    sizeBytes: file.size,
    keep: (transferId) => {
      chosen.set(transferId, file);
      return Promise.resolve();
    },
    discard: () => undefined,
  };
}

export const chosenAs = ({ file, name, folder }: NamedFile) => chosenFrom(file, name, folder);

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const { assets } = await getDocumentAsync({ multiple, base64: false });
  return (assets ?? []).flatMap(({ file, uri }) => {
    URL.revokeObjectURL(uri);
    return file ? [chosenFrom(file)] : [];
  });
}

async function pickFolder(): Promise<ChosenFolder> {
  const input = document.createElement('input');
  input.type = 'file';
  input.webkitdirectory = true;
  input.hidden = true;
  document.body.append(input);
  const picked = new Promise<readonly File[]>((resolve) => {
    input.addEventListener('change', () => resolve(Array.from(input.files ?? [])));
    input.addEventListener('cancel', () => resolve([]));
  });
  input.click();
  const found = await picked;
  input.remove();
  if (found.length === 0) return { files: [] };
  const { files, problem } = readFolder(found);
  return { files: files.map(chosenAs), problem };
}

const opensFolders =
  'HTMLInputElement' in globalThis && 'webkitdirectory' in HTMLInputElement.prototype;

export const chooseFolder: ChooseFolder | undefined = opensFolders ? pickFolder : undefined;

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
