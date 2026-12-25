import { Directory, File, Paths } from 'expo-file-system';

export const extension = '.aac';
export const bitsPerSecond = 64_000;

const silentFrame = [0xff, 0xf1, 0x60, 0x40, 0x01, 0xbf, 0xfc, 0x00, 0xc8, 0x00, 0x80, 0x23, 0x80];
const silentFrames = 10;
const silence = new Uint8Array(Array.from({ length: silentFrames }, () => silentFrame).flat());

const emptySound = /^temp_[0-9a-f-]{36}\.pcm$/;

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

export function endInSilence(name: string): void {
  if (holdsSound(name)) fileOf(name).writeSync(silence, { append: true });
}

export function remove(name: string): void {
  const file = fileOf(name);
  if (file.exists) file.delete();
}

export function removeEmptySounds(): void {
  try {
    for (const entry of new Directory(Paths.cache).list()) {
      if (entry instanceof File && emptySound.test(entry.name)) entry.delete();
    }
  } catch {
    return;
  }
}
