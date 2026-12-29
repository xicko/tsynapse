import { Directory, File, Paths } from 'expo-file-system';
import { shareAsync } from 'expo-sharing';

export type TextFile = {
  readonly name: string;
  readonly text: string;
  readonly mediaType: string;
  readonly appleType: string;
};

export async function giveText({ name, text, mediaType, appleType }: TextFile): Promise<void> {
  const folder = new Directory(Paths.cache, 'shared-page');
  if (folder.exists) folder.delete();
  folder.create({ intermediates: true });
  const file = new File(folder, name);
  await file.write(text);
  await shareAsync(file.uri, { mimeType: mediaType, UTI: appleType, dialogTitle: name });
}
