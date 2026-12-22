import { useSyncExternalStore } from 'react';
import { AppState } from 'react-native';

function subscribe(listener: () => void): () => void {
  const subscription = AppState.addEventListener('change', listener);
  return () => subscription.remove();
}

function isVisible(): boolean {
  return AppState.currentState !== 'background';
}

export function useAppVisible(): boolean {
  return useSyncExternalStore(subscribe, isVisible, isVisible);
}
