import { getDocumentAsync } from 'expo-document-picker';

import type { DesktopShell } from '@/desktop/desktop-shell';
import { findShell } from '@/desktop/shell';

import { readFolder, type NamedFile } from './dropped-files';
import { hold } from './held-sources.web';
import { chooseInShell, handOverCopyOf } from './shell-files.web';
import { thumbnailOf } from './thumbnail.web';
import type { ChooseFolder, ChosenFile, ChosenFolder } from './types';

export { dropSource, dropUnknownSources, findSource } from './held-sources.web';

type ChooseOptions = { readonly multiple: boolean };

export function chosenFrom(file: File, name = file.name, folder?: string): ChosenFile {
  const shell = findShell();
  const content = {
    size: file.size,
    read: (start: number, end: number) => file.slice(start, end).arrayBuffer(),
    thumbnail: () => thumbnailOf(file),
  };
  const handOver = shell && handOverCopyOf(shell, content);
  return {
    name,
    folder,
    mediaType: file.type || undefined,
    sizeBytes: file.size,
    canBeFetched: shell !== undefined,
    keep: (transferId) => hold(transferId, { ...content, handOver }),
    discard: () => undefined,
  };
}

export const chosenAs = ({ file, name, folder }: NamedFile) => chosenFrom(file, name, folder);

async function chooseOnDisk(shell: DesktopShell, multiple: boolean) {
  const { files, problem } = await chooseInShell(shell, multiple ? 'files' : 'file');
  if (problem === undefined) return files;
  for (const file of files) file.discard();
  throw new Error(problem);
}

export async function chooseFiles({ multiple }: ChooseOptions): Promise<readonly ChosenFile[]> {
  const shell = findShell();
  if (shell) return chooseOnDisk(shell, multiple);
  const { assets } = await getDocumentAsync({ multiple, base64: false });
  return (assets ?? []).flatMap(({ file, uri }) => {
    URL.revokeObjectURL(uri);
    return file ? [chosenFrom(file)] : [];
  });
}

async function pickFolder(): Promise<ChosenFolder> {
  const shell = findShell();
  if (shell) return chooseInShell(shell, 'folder');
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

export const chooseFolder: ChooseFolder | undefined =
  opensFolders || findShell() ? pickFolder : undefined;
