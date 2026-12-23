import { storage, storageKeys } from '@/storage/storage';

import { tabs, type TabName } from './tabs';

export function rememberTab(name: string): void {
  if (storage.getString(storageKeys.lastTab) !== name) storage.set(storageKeys.lastTab, name);
}

export function lastTab(): TabName {
  const remembered = storage.getString(storageKeys.lastTab);
  return tabs.find(({ name }) => name === remembered)?.name ?? 'devices';
}
