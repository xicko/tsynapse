import { getNetworkStateAsync } from 'expo-network';
import { tsynapseNative, type Tailscale, type TailnetState } from 'tsynapse-native';
import { create } from 'zustand';

import { tailscaleCheck, type TailscaleCheck } from './tailscale-check';

type Tailnet = {
  readonly state: TailnetState;
  readonly known: boolean;
  readonly exitNode: boolean;
};

type Settle = (next: Tailnet) => void;

type TailnetHandlers = {
  readonly onLost: () => void;
  readonly onBack: () => void;
};

type Lookout = {
  readonly look: () => void;
  readonly cameToFront: () => void;
  readonly stop: () => void;
};

export type TailnetWatch = {
  readonly cameToFront: () => void;
  readonly networkChanged: () => void;
  readonly stop: () => void;
};

const unknown: Tailnet = { state: 'ok', known: false, exitNode: false };

export const useTailnetStore = create<Tailnet>(() => unknown);

function askThePhone(tailscale: Tailscale, check: TailscaleCheck | null, settle: Settle): Lookout {
  const look = () => {
    const state = tailscale.readState();
    settle({ state, known: true, exitNode: state === 'ok' && check?.read() === 'EXIT_NODE' });
  };
  const unfollow = [tailscale.onChanged(look), check?.onChanged(look)];
  return {
    look,
    cameToFront: () => {
      look();
      tailscale.connectIfOff();
    },
    stop: () => unfollow.forEach((end) => end?.()),
  };
}

function askTheCheck(check: TailscaleCheck, settle: Settle): Lookout {
  let latest = 0;
  const look = () => {
    latest += 1;
    const asked = latest;
    const found = check.read();
    if (found !== 'NONE') {
      settle({ state: 'ok', known: found !== 'UNKNOWN', exitNode: found === 'EXIT_NODE' });
      return;
    }
    const settleIfLatest = (next: Tailnet) => {
      if (asked === latest) settle(next);
    };
    void getNetworkStateAsync().then(
      ({ isConnected }) =>
        settleIfLatest(isConnected ? { state: 'off', known: true, exitNode: false } : unknown),
      () => settleIfLatest(unknown),
    );
  };
  const unfollow = check.onChanged(look);
  return {
    look,
    cameToFront: look,
    stop: () => {
      latest += 1;
      unfollow();
    },
  };
}

export function watchTailnet({ onLost, onBack }: TailnetHandlers): TailnetWatch {
  const settle: Settle = (next) => {
    const before = useTailnetStore.getState();
    useTailnetStore.setState(next);
    if (next.state === before.state) return;
    if (next.state !== 'ok') {
      if (before.state === 'ok') onLost();
    } else if (next.known) onBack();
  };
  const { tailscale } = tsynapseNative;
  const lookout = tailscale
    ? askThePhone(tailscale, tailscaleCheck, settle)
    : tailscaleCheck && askTheCheck(tailscaleCheck, settle);
  lookout?.cameToFront();
  return {
    cameToFront: () => lookout?.cameToFront(),
    networkChanged: () => lookout?.look(),
    stop: () => {
      lookout?.stop();
      useTailnetStore.setState(unknown);
    },
  };
}
