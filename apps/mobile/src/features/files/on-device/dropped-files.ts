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
const madeBySystem = new Set(['.DS_Store', 'Thumbs.db', 'desktop.ini']);

export const tooMany = `Up to ${mostFiles} files go at once. Make an archive of the folder and send that.`;

export const emptyFolder = 'There is no file in this folder.';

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
  const waiting = [...folders];
  for (let folder = waiting.shift(); folder; folder = waiting.shift()) {
    for (const entry of await entriesIn(folder)) {
      if (isFolder(entry)) waiting.push(entry);
      else if (isFile(entry) && !madeBySystem.has(entry.name)) {
        if (found.length === room) return undefined;
        found.push(inFolder(await fileOf(entry), entry.fullPath));
      }
    }
  }
  return found;
}

const readable = (files: readonly NamedFile[]): ReadFiles =>
  files.length > 0 ? { files } : { files, problem: emptyFolder };

export function readFolder(files: readonly File[]): ReadFiles {
  const wanted = files.filter(({ name }) => !madeBySystem.has(name));
  if (wanted.length > mostFiles) return { files: [], problem: tooMany };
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
  if (single.length > mostFiles) return { files: [], problem: tooMany };
  try {
    const inFolders = await filesUnder(folders, mostFiles - single.length);
    if (!inFolders) return { files: single, problem: tooMany };
    return readable([...single, ...inFolders]);
  } catch {
    return { files: single, problem: 'The folder could not be read.' };
  }
}
