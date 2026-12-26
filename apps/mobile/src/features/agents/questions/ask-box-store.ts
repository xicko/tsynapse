import { create } from 'zustand';

import { openPage } from '@/navigation/places';

export const questionDraft = 'question';

type AskBoxState = {
  readonly open: boolean;
  readonly times: number;
  readonly show: () => void;
  readonly hide: () => void;
};

export const useAskBoxStore = create<AskBoxState>((set) => ({
  open: false,
  times: 0,
  show: () => set(({ times }) => ({ open: true, times: times + 1 })),
  hide: () => set({ open: false }),
}));

export function openAskBox(): void {
  useAskBoxStore.getState().show();
  openPage('/agents');
}
