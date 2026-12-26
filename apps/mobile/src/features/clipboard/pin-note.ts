import { storage, storageKeys } from '@/storage/storage';

export const pinNote =
  'A pinned text is on all your devices until you remove it. The hub keeps it on its disk, so it is in the backups too.';

export const isPinExplained = () => storage.getBoolean(storageKeys.pinsExplained) ?? false;

export const notePinExplained = () => storage.set(storageKeys.pinsExplained, true);
