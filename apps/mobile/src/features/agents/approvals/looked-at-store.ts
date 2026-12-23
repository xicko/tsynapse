import { create } from 'zustand';

type LookedAtState = {
  readonly ids: ReadonlySet<string>;
  readonly look: (ids: readonly string[]) => void;
};

export const useLookedAtStore = create<LookedAtState>((set, get) => ({
  ids: new Set(),
  look: (added) => {
    const { ids } = get();
    if (added.some((id) => !ids.has(id))) set({ ids: new Set([...ids, ...added]) });
  },
}));
