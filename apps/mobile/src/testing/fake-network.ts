import { act } from '@testing-library/react-native';

type FakeNetworkState = {
  readonly type: 'WIFI' | 'CELLULAR' | 'NONE';
  readonly isConnected: boolean;
};
type Listener = (state: FakeNetworkState) => void;

const wifi: FakeNetworkState = { type: 'WIFI', isConnected: true };
const listeners = new Set<Listener>();
let current = wifi;

export function getNetworkStateAsync(): Promise<FakeNetworkState> {
  return Promise.resolve(current);
}

export function addNetworkStateListener(listener: Listener) {
  listeners.add(listener);
  return { remove: () => listeners.delete(listener) };
}

export function networkListeners(): number {
  return listeners.size;
}

export function setNetwork(type: FakeNetworkState['type']) {
  current = { type, isConnected: type !== 'NONE' };
}

export function changeNetwork(type: FakeNetworkState['type']) {
  setNetwork(type);
  act(() => {
    for (const listener of listeners) listener(current);
  });
}

export function resetNetwork() {
  listeners.clear();
  current = wifi;
}
