import { create } from 'zustand';

import { ownRelease } from '@/releases/own-release';

type NewPage = {
  readonly own: string | undefined;
  readonly release: string | undefined;
  readonly isOffered: boolean;
  readonly hear: (release: string) => void;
};

export const useNewPageStore = create<NewPage>((set) => ({
  own: undefined,
  release: undefined,
  isOffered: false,
  hear: (release) => set(({ own = ownRelease() ?? release }) => ({ own, release })),
}));
