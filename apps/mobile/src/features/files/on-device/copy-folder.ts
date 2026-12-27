import { Directory, File, Paths } from 'expo-file-system';

function dropFolder(name: string): void {
  const folder = new Directory(Paths.cache, name);
  if (folder.exists) folder.delete();
}

export function createCopyFolder(name: string, leftByPickers: readonly string[]) {
  const folder = () => new Directory(Paths.cache, name);
  const copyOf = (key: string) => new File(folder(), key);

  function placeForCopy(key: string): File {
    folder().create({ intermediates: true, idempotent: true });
    return copyOf(key);
  }

  function dropCopy(key: string): void {
    const copy = copyOf(key);
    if (copy.exists) copy.delete();
  }

  function dropUnknownCopies(known: ReadonlySet<string>): void {
    leftByPickers.forEach(dropFolder);
    if (!folder().exists) return;
    for (const { name: key } of folder().list()) if (!known.has(key)) dropCopy(key);
  }

  return { copyOf, placeForCopy, dropCopy, dropUnknownCopies };
}
