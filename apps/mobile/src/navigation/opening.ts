import { AppState } from 'react-native';

import { storage, storageKeys } from '@/storage/storage';

const safeAfter = 10_000;

export function endedWhileOpening(): boolean {
  return storage.getBoolean(storageKeys.opening) ?? false;
}

export function beginOpening(): void {
  storage.set(storageKeys.opening, true);
}

export function followOpening(): () => void {
  beginOpening();
  const isOpen = () => storage.delete(storageKeys.opening);
  const timer = setTimeout(isOpen, safeAfter);
  const appState = AppState.addEventListener('change', isOpen);
  return () => {
    clearTimeout(timer);
    appState.remove();
  };
}
