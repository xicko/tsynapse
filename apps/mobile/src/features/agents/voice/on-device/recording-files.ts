import { Directory, File, Paths } from 'expo-file-system';

export const extension = '.aac';
export const bitsPerSecond = 64_000;

const folder = () => new Directory(Paths.document, 'Audio');

export const fileOf = (name: string) => new File(folder(), `${name}${extension}`);

export function names(): readonly string[] {
  if (!folder().exists) return [];
  return folder()
    .list()
    .flatMap(({ name }) => (name.endsWith(extension) ? name.slice(0, -extension.length) : []));
}

export function holdsSound(name: string): boolean {
  const file = fileOf(name);
  return file.exists && file.size > 0;
}

export function remove(name: string): void {
  const file = fileOf(name);
  if (file.exists) file.delete();
}
