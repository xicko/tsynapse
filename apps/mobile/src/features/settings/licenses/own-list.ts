import { File, Paths } from 'expo-file-system';

export async function readOwnList(): Promise<string | undefined> {
  const list = new File(Paths.bundle, 'licenses.txt');
  return list.exists ? list.text() : undefined;
}
