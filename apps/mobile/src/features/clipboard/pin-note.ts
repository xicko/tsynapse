import { t } from '@lingui/core/macro';

import { storage, storageKeys } from '@/storage/storage';

export const pinNote = t`A pinned text stays on the disk of the hub and in its backups.`;

export const isPinExplained = () => storage.getBoolean(storageKeys.pinsExplained) ?? false;

export const notePinExplained = () => storage.set(storageKeys.pinsExplained, true);
