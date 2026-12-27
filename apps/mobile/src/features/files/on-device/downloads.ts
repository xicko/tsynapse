import { Directory, File, FileMode, Paths } from 'expo-file-system';
import { shareAsync } from 'expo-sharing';
import { Platform } from 'react-native';
import { tsynapseNative, type NativeTransfers } from 'tsynapse-native';

import { digestOf } from './digest';
import { safeFileName } from './safe-file-name';
import type { DownloadStore, FolderCopy, KeptDownload } from './types';

const spareBytes = 50 << 20;

const downloads = () => new Directory(Paths.cache, 'downloads');
const placeOf = (transferId: string) => new Directory(downloads(), transferId);
const partOf = (transferId: string) => new File(placeOf(transferId), 'part');
const finishedFolder = (transferId: string) => new Directory(placeOf(transferId), 'finished');
const finishedFile = (transferId: string, name: string) =>
  new File(finishedFolder(transferId), safeFileName(name));

async function append(transferId: string, offset: number, bytes: Uint8Array): Promise<void> {
  const part = partOf(transferId);
  if (!part.exists) part.create({ intermediates: true });
  const handle = part.open(FileMode.ReadWrite);
  try {
    handle.offset = offset;
    await handle.writeBytes(bytes);
  } finally {
    handle.close();
  }
}

function drop(transferId: string): void {
  const place = placeOf(transferId);
  if (place.exists) place.delete();
}

function hasCode(error: unknown, code: string): boolean {
  return error instanceof Error && 'code' in error && error.code === code;
}

function nativeTransfers(): NativeTransfers {
  if (!tsynapseNative.transfers) throw new Error('This device cannot open saved files.');
  return tsynapseNative.transfers;
}

const open = ({ id }: KeptDownload) => nativeTransfers().open(id);

async function share({ id, name, mediaType, savedUri }: KeptDownload): Promise<void> {
  if (savedUri) return nativeTransfers().share(id);
  await shareAsync(finishedFile(id, name).uri, { mimeType: mediaType, dialogTitle: name });
}

async function saveToFolder({ id, name, savedUri }: KeptDownload): Promise<FolderCopy> {
  try {
    const folder = await Directory.pickDirectoryAsync();
    const file = savedUri ? new File(savedUri) : finishedFile(id, name);
    await file.copy(folder);
    return 'saved';
  } catch (error) {
    if (hasCode(error, 'ERR_PICKER_CANCELLED')) return 'cancelled';
    if (hasCode(error, 'ERR_DESTINATION_ALREADY_EXISTS')) return 'exists';
    throw error;
  }
}

export const downloadStore: DownloadStore | undefined = {
  received: (transferId) => partOf(transferId).size,
  hasRoomFor: (bytes) => Paths.availableDiskSpace >= bytes + spareBytes,
  append,
  digest: (transferId, options) => digestOf(partOf(transferId), options),
  finish: async (transferId, name) => {
    finishedFolder(transferId).create({ intermediates: true, idempotent: true });
    await partOf(transferId).move(finishedFile(transferId, name), { overwrite: true });
  },
  has: (transferId, name) => finishedFile(transferId, name).exists,
  open,
  share,
  ...(Platform.OS === 'android' ? { saveToFolder } : {}),
  drop,
  dropUnknown: (knownIds) => {
    if (!downloads().exists) return;
    for (const { name } of downloads().list()) {
      if (!knownIds.has(name)) drop(name);
    }
  },
};

export const downloadInBrowser: ((url: string) => void) | undefined = undefined;
