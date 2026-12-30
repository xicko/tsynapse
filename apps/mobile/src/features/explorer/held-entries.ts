import { create } from 'zustand';

import type { ChosenEntries } from './provider';
import type { Spot } from './spot';

export type Source = { readonly from: Spot; readonly folderName: string };

export type HeldEntries = Source & {
  readonly wanted: ChosenEntries;
  readonly count: number;
  readonly name: string | undefined;
  readonly moves: boolean;
};

type HeldEntriesState = {
  readonly held: HeldEntries | undefined;
  readonly hold: (held: HeldEntries) => void;
  readonly forget: () => void;
};

export const useHeldEntriesStore = create<HeldEntriesState>((set) => ({
  held: undefined,
  hold: (held) => set({ held }),
  forget: () => set({ held: undefined }),
}));
