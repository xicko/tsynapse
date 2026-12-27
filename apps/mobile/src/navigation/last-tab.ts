import { storage, storageKeys } from '@/storage/storage';

import { useTabOrderStore } from './tab-order-store';
import { tabNamed, type TabName } from './tabs';

export function rememberTab(pathname: string): void {
  const name = tabNamed(pathname.slice(1))?.name;
  if (!name) return;
  useTabOrderStore.getState().count(name, Date.now());
  if (storage.getString(storageKeys.lastTab) !== name) storage.set(storageKeys.lastTab, name);
}

export function lastTab(): TabName {
  return tabNamed(storage.getString(storageKeys.lastTab))?.name ?? 'devices';
}
