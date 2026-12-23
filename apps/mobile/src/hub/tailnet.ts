import type { TailnetState } from 'tsynapse-native';
import { tsynapseNative } from 'tsynapse-native';
import { create } from 'zustand';

type TailnetHandlers = {
  readonly onLost: () => void;
  readonly onBack: () => void;
};

export type TailnetWatch = {
  readonly cameToFront: () => void;
  readonly stop: () => void;
};

export const useTailnetStore = create<{ readonly state: TailnetState }>(() => ({ state: 'ok' }));

export function watchTailnet({ onLost, onBack }: TailnetHandlers): TailnetWatch {
  const { tailscale } = tsynapseNative;
  if (!tailscale) return { cameToFront: () => undefined, stop: () => undefined };
  const look = () => {
    const before = useTailnetStore.getState().state;
    const state = tailscale.readState();
    if (state === before) return;
    useTailnetStore.setState({ state });
    if (state === 'ok') onBack();
    else if (before === 'ok') onLost();
  };
  const cameToFront = () => {
    look();
    tailscale.connectIfOff();
  };
  const unfollow = tailscale.onChanged(look);
  cameToFront();
  return {
    cameToFront,
    stop: () => {
      unfollow();
      useTailnetStore.setState({ state: 'ok' });
    },
  };
}
