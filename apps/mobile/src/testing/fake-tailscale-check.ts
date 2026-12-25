import { act } from '@testing-library/react-native';
import type { TailscaleStateType } from 'expo-tailscale-check';

const listeners = new Set<() => void>();
let current: TailscaleStateType = 'UNKNOWN';

export default {
  getState: () => current,
  addListener: (_: 'onStateChange', listener: () => void) => {
    listeners.add(listener);
    return { remove: () => listeners.delete(listener) };
  },
};

export function setTailscaleCheck(state: TailscaleStateType) {
  current = state;
}

export async function changeTailscaleCheck(...states: readonly TailscaleStateType[]) {
  await act(async () => {
    for (const state of states) {
      current = state;
      for (const listener of listeners) listener();
    }
    await Promise.resolve();
  });
}

export function tailscaleCheckListeners(): number {
  return listeners.size;
}

export function resetTailscaleCheck() {
  listeners.clear();
  current = 'UNKNOWN';
}
