import { onlineManager } from '@tanstack/react-query';
import { useSyncExternalStore } from 'react';

import { isLoopback } from './address';
import { useHub } from './hub-session';

const subscribe = (listener: () => void) => onlineManager.subscribe(listener);
const isOnline = () => onlineManager.isOnline();

export function useOffline(): boolean {
  const { hubUrl } = useHub();
  const online = useSyncExternalStore(subscribe, isOnline, isOnline);
  return !online && !isLoopback(hubUrl);
}
