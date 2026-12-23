type Dragged = Pick<DataTransfer, 'types'>;
type DroppedItem = Pick<DataTransferItem, 'kind' | 'getAsFile' | 'webkitGetAsEntry'>;
type Dropped = { readonly items: ArrayLike<DroppedItem> };
type Found = { readonly file: File; readonly path: string };

export type NamedFile = { readonly file: File; readonly name: string };
export type ReadFiles = { readonly files: readonly NamedFile[]; readonly problem?: string };

const mostFiles = 500;
const longestName = 200;
const madeBySystem = new Set(['.DS_Store', 'Thumbs.db', 'desktop.ini']);

const tooMany = `Up to ${mostFiles} files go at once. Make an archive of the folder and send that.`;

export function carriesFiles(dragged: Dragged | null): boolean {
  return dragged?.types.includes('Files') ?? false;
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
  const found: Found[] = [];
  const waiting = [...folders];
  for (let folder = waiting.shift(); folder; folder = waiting.shift()) {
    for (const entry of await entriesIn(folder)) {
      if (isFolder(entry)) waiting.push(entry);
      else if (isFile(entry) && !madeBySystem.has(entry.name)) {
        if (found.length === room) return undefined;
        found.push({ file: await fileOf(entry), path: entry.fullPath });
      }
    }
  }
  return found;
}

function withNames(found: readonly Found[]): readonly NamedFile[] {
  const count = new Map<string, number>();
  for (const { file } of found) count.set(file.name, (count.get(file.name) ?? 0) + 1);
  return found.map(({ file, path }) => {
    if (count.get(file.name) === 1) return { file, name: file.name };
    const name = path.split('/').filter(Boolean).join(' - ');
    return { file, name: name.slice(-longestName) || file.name };
  });
}

export async function readDrop({ items }: Dropped): Promise<ReadFiles> {
  const folders: FileSystemDirectoryEntry[] = [];
  const single: Found[] = [];
  for (const item of Array.from(items)) {
    if (item.kind !== 'file') continue;
    const entry = item.webkitGetAsEntry();
    const file = item.getAsFile();
    if (entry && isFolder(entry)) folders.push(entry);
    else if (file) single.push({ file, path: file.name });
  }
  if (single.length > mostFiles) return { files: [], problem: tooMany };
  try {
    const inFolders = await filesUnder(folders, mostFiles - single.length);
    if (!inFolders) return { files: withNames(single), problem: tooMany };
    const files = withNames([...single, ...inFolders]);
    return files.length > 0 ? { files } : { files, problem: 'There is no file in this folder.' };
  } catch {
    return { files: withNames(single), problem: 'The folder could not be read.' };
  }
}
