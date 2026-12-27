import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage, storageKeys } from '@/storage/storage';

const keptSessions = 200;

export type Look = { readonly since: string; readonly turn: number };
type Looks = Readonly<Record<string, Look>>;

type LookState = {
  readonly looks: Looks;
  readonly look: (session: string, look: Look) => void;
};

function isLook(value: unknown): value is Look {
  if (typeof value !== 'object' || value === null) return false;
  const { since, turn } = value as Partial<Record<string, unknown>>;
  return typeof since === 'string' && typeof turn === 'number';
}

export function savedLooks(): Looks {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.agentsLastLooks) ?? '{}');
    if (typeof saved !== 'object' || saved === null) return {};
    return Object.fromEntries(
      Object.entries(saved).filter((entry): entry is [string, Look] => isLook(entry[1])),
    );
  } catch {
    return {};
  }
}

export const useLastLookStore = create<LookState>((set, get) => ({
  looks: savedLooks(),
  look: (session, look) => {
    const { [session]: before, ...others } = get().looks;
    if (before?.since === look.since && before.turn >= look.turn) return;
    const kept = [...Object.entries(others), [session, look] as const].slice(-keptSessions);
    const looks: Looks = Object.fromEntries(kept);
    storage.set(storageKeys.agentsLastLooks, JSON.stringify(looks));
    set({ looks });
  },
}));

readAgainWhenHubMoves(() => useLastLookStore.setState({ looks: savedLooks() }));
