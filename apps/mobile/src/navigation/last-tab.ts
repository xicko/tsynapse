import { storage, storageKeys } from '@/storage/storage';

import { tabs, type TabName } from './tabs';

const tabNamed = (wanted: string | undefined) => tabs.find(({ name }) => name === wanted)?.name;

export function rememberTab(pathname: string): void {
  const name = tabNamed(pathname.slice(1));
  if (name && storage.getString(storageKeys.lastTab) !== name) {
    storage.set(storageKeys.lastTab, name);
  }
}

export function lastTab(): TabName {
  return tabNamed(storage.getString(storageKeys.lastTab)) ?? 'devices';
}
