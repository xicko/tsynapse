import { getDocumentAsync } from 'expo-document-picker';

import { digestOf, readPiece, type Content } from './digest.web';
import { readFolder, type NamedFile } from './dropped-files';
import { thumbnailOf } from './thumbnail.web';
import type { ChooseFolder, ChosenFile, ChosenFolder, UploadSource } from './types';

type ChooseOptions = { readonly multiple: boolean };

type Held = Content & {
  readonly thumbnail: () => Promise<Blob | undefined>;
  readonly letGo?: () => void;
};

const held = new Map<string, Held>();

export function hold(transferId: string, content: Held): Promise<void> {
  dropSource(transferId);
  held.set(transferId, content);
  return Promise.resolve();
}

export function chosenFrom(file: File, name = file.name, folder?: string): ChosenFile {
  const content = {
    size: file.size,
    read: (start: number, end: number) => file.slice(start, end).arrayBuffer(),
    thumbnail: () => thumbnailOf(file),
  };
  return {
    name,
    folder,
    mediaType: file.type || undefined,
    sizeBytes: file.size,
    keep: (transferId) => hold(transferId, content),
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
  const content = held.get(transferId);
  if (!content) return undefined;
  return {
    read: (start, end) => readPiece(content, start, end),
    digest: (options) => digestOf(content, options),
    thumbnail: content.thumbnail,
  };
}

export function dropSource(transferId: string): void {
  held.get(transferId)?.letGo?.();
  held.delete(transferId);
}

export function dropUnknownSources(knownIds: ReadonlySet<string>): void {
  for (const transferId of held.keys()) {
    if (!knownIds.has(transferId)) dropSource(transferId);
  }
}
