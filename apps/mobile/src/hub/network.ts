import { onlineManager } from '@tanstack/react-query';
import { addNetworkStateListener, getNetworkStateAsync, type NetworkState } from 'expo-network';

export function watchNetwork(onChange: () => void): () => void {
  let known: NetworkState | undefined;
  const apply = (state: NetworkState) => {
    const changed = known !== undefined && known.type !== state.type;
    known = state;
    const connected = state.isConnected !== false;
    onlineManager.setOnline(connected);
    if (changed && connected) onChange();
  };
  const subscription = addNetworkStateListener(apply);
  void getNetworkStateAsync().then(
    (state) => {
      if (known === undefined) apply(state);
    },
    () => undefined,
  );
  return () => subscription.remove();
}
