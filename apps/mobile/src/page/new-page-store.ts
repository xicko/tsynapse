import { create } from 'zustand';

type NewPage = {
  readonly own: string | undefined;
  readonly isOld: boolean;
  readonly hear: (release: string) => void;
};

export const useNewPageStore = create<NewPage>((set) => ({
  own: undefined,
  isOld: false,
  hear: (release) =>
    set(({ own = release }) => ({
      own,
      isOld: release !== own,
    })),
}));
