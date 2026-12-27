import { AppState } from 'react-native';
import { tsynapseNative } from 'tsynapse-native';

import { storage, storageKeys } from '@/storage/storage';

const safeAfter = 10_000;
const loadedAt = Date.now();

function processStartedAt(): number {
  return tsynapseNative.services?.processStartedAt() ?? loadedAt;
}

export function endedWhileOpening(): boolean {
  const opening = storage.getNumber(storageKeys.opening);
  return opening !== undefined && opening !== processStartedAt();
}

export function beginOpening(): void {
  storage.set(storageKeys.opening, processStartedAt());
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
