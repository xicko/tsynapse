import { Keyboard } from 'react-native';
import { tsynapseNative } from 'tsynapse-native';

import { isLocked, useLockStore } from '@/lock/lock-store';

function isBehindTheLock(): boolean {
  const lock = useLockStore.getState();
  return isLocked(lock) || (lock.lockEnabled && lock.covered);
}

export const isPageFree = (): boolean =>
  !Keyboard.isVisible() && !isBehindTheLock() && !tsynapseNative.updates?.isOnCall();
