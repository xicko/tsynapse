import { t } from '@lingui/core/macro';

type Dragged = Pick<DataTransfer, 'types'>;
type DroppedItem = Pick<DataTransferItem, 'kind' | 'getAsFile' | 'webkitGetAsEntry'>;
type Dropped = { readonly items: ArrayLike<DroppedItem> };

export type NamedFile = {
  readonly file: File;
  readonly name: string;
  readonly folder?: string;
};
export type ReadFiles = { readonly files: readonly NamedFile[]; readonly problem?: string };

export const mostFiles = 500;
export const mostCounted = 10_000;
const madeBySystem = new Set(['.DS_Store', 'Thumbs.db', 'desktop.ini']);

export function tooMany(count: number): string {
  const files = Math.min(count, mostCounted).toLocaleString('en');
  return count > mostCounted
    ? t`Up to ${mostFiles} files can be sent together, and these are more than ${files}. Make an archive of them and send that.`
    : t`Up to ${mostFiles} files can be sent together, and these are ${files}. Make an archive of them and send that.`;
}

export const emptyFolder = t`There is no file in this folder.`;

export function carriesFiles(dragged: Dragged | null): boolean {
  return dragged?.types.includes('Files') ?? false;
}

const partsOf = (path: string) => path.split('/').filter(Boolean);

function inFolder(file: File, path: string): NamedFile {
  const folder = partsOf(path).slice(0, -1).join('/');
  return { file, name: file.name, ...(folder ? { folder } : {}) };
}

const isFolder = (entry: FileSystemEntry): entry is FileSystemDirectoryEntry => entry.isDirectory;
const isFile = (entry: FileSystemEntry): entry is FileSystemFileEntry => entry.isFile;

const fileOf = (entry: FileSystemFileEntry) =>
  new Promise<File>((resolve, reject) => entry.file(resolve, reject));

async function entriesIn(folder: FileSystemDirectoryEntry): Promise<readonly FileSystemEntry[]> {
  const reader = folder.createReader();
  const readSome = () =>
    new Promise<FileSystemEntry[]>((resolve, reject) => reader.readEntries(resolve, reject));
  const entries: FileSystemEntry[] = [];
  let some = await readSome();
  while (some.length > 0) {
    entries.push(...some);
    some = await readSome();
  }
  return entries;
}

async function filesUnder(folders: readonly FileSystemDirectoryEntry[], room: number) {
  const found: NamedFile[] = [];
  let count = 0;
  const waiting = [...folders];
  for (let folder = waiting.shift(); folder; folder = waiting.shift()) {
    for (const entry of await entriesIn(folder)) {
      if (isFolder(entry)) waiting.push(entry);
      else if (isFile(entry) && !madeBySystem.has(entry.name)) {
        count += 1;
        if (count > mostCounted) return { found, count };
        if (count <= room) found.push(inFolder(await fileOf(entry), entry.fullPath));
      }
    }
  }
  return { found, count };
}

const readable = (files: readonly NamedFile[]): ReadFiles =>
  files.length > 0 ? { files } : { files, problem: emptyFolder };

export function readFolder(files: readonly File[]): ReadFiles {
  const wanted = files.filter(({ name }) => !madeBySystem.has(name));
  if (wanted.length > mostFiles) return { files: [], problem: tooMany(wanted.length) };
  return readable(wanted.map((file) => inFolder(file, file.webkitRelativePath)));
}

export async function readDrop({ items }: Dropped): Promise<ReadFiles> {
  const folders: FileSystemDirectoryEntry[] = [];
  const single: NamedFile[] = [];
  for (const item of Array.from(items)) {
    if (item.kind !== 'file') continue;
    const entry = item.webkitGetAsEntry();
    const file = item.getAsFile();
    if (entry && isFolder(entry)) folders.push(entry);
    else if (file) single.push({ file, name: file.name });
  }
  const kept = single.length > mostFiles ? [] : single;
  try {
    const { found, count } = await filesUnder(folders, mostFiles - single.length);
    const all = single.length + count;
    return all > mostFiles
      ? { files: kept, problem: tooMany(all) }
      : readable([...single, ...found]);
  } catch {
    return { files: kept, problem: t`Could not read the folder.` };
  }
}
