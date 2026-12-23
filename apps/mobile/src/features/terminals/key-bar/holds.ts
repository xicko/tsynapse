import { createStore, type StoreApi } from 'zustand';

import type { Modifiers } from '../emulator/key-sequence';

export type Hold = 'off' | 'once' | 'locked';
export type Holds = { readonly ctrl: Hold; readonly alt: Hold };
export type HoldsStore = StoreApi<Holds>;

const nextHold: Readonly<Record<Hold, Hold>> = { off: 'once', once: 'locked', locked: 'off' };

export function createHolds(): HoldsStore {
  return createStore(() => ({ ctrl: 'off', alt: 'off' }));
}

export function pressModifier(holds: HoldsStore, modifier: keyof Holds) {
  holds.setState((current) => ({ [modifier]: nextHold[current[modifier]] }));
}

export function takeModifiers(holds: HoldsStore): Modifiers {
  const { ctrl, alt } = holds.getState();
  if (ctrl === 'once') holds.setState({ ctrl: 'off' });
  if (alt === 'once') holds.setState({ alt: 'off' });
  return { ctrl: ctrl !== 'off', alt: alt !== 'off' };
}
