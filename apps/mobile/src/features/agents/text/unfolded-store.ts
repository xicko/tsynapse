import { create } from 'zustand';

type UnfoldedState = {
  readonly unfolded: ReadonlySet<string>;
  readonly toggle: (id: string) => void;
};

export const useUnfoldedStore = create<UnfoldedState>((set) => ({
  unfolded: new Set(),
  toggle: (id) =>
    set(({ unfolded }) => {
      const next = new Set(unfolded);
      if (!next.delete(id)) next.add(id);
      return { unfolded: next };
    }),
}));
