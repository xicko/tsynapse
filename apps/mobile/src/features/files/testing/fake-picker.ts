import type { DocumentPickerAsset, DocumentPickerResult } from 'expo-document-picker';
import { Directory, File, Paths } from 'expo-file-system';

import { chooseFiles } from '../on-device/sources';
import type { ChosenFile } from '../on-device/types';

const picked: DocumentPickerAsset[] = [];

export function getDocumentAsync(): Promise<DocumentPickerResult> {
  const assets = picked.splice(0);
  return Promise.resolve(
    assets.length === 0 ? { canceled: true, assets: null } : { canceled: false, assets },
  );
}

export function nextPick(name: string, content: Uint8Array, mimeType?: string): string {
  const folder = new Directory(Paths.cache, `picked-${Date.now()}-${picked.length}`);
  folder.create({ intermediates: true, idempotent: true });
  const file = new File(folder, name);
  file.writeSync(content);
  picked.push({ uri: file.uri, name, lastModified: 0, ...(mimeType ? { mimeType } : {}) });
  return file.uri;
}

export async function pickFile(name: string, content: Uint8Array): Promise<ChosenFile> {
  nextPick(name, content);
  const [file] = await chooseFiles({ multiple: false });
  if (!file) throw new Error('No file was chosen.');
  return file;
}
