import { onlineManager } from '@tanstack/react-query';
import { addNetworkStateListener, getNetworkStateAsync, type NetworkState } from 'expo-network';

import { triedAgainLater } from './let-pass';

export type NetworkHandlers = {
  readonly onLost: () => void;
  readonly onChanged: () => void;
};

export function watchNetwork({ onLost, onChanged }: NetworkHandlers): () => void {
  let known: NetworkState | undefined;
  const apply = (state: NetworkState) => {
    const changed = known !== undefined && known.type !== state.type;
    known = state;
    const connected = state.isConnected !== false;
    onlineManager.setOnline(connected);
    if (!connected) onLost();
    else if (changed) onChanged();
  };
  const subscription = addNetworkStateListener(apply);
  void getNetworkStateAsync().then((state) => {
    if (known === undefined) apply(state);
  }, triedAgainLater);
  return () => subscription.remove();
}
