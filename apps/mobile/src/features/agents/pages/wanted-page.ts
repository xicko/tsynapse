import { create } from 'zustand';

type WantedPages = {
  readonly addresses: Readonly<Record<string, string>>;
  readonly want: (sessionId: string, address: string) => void;
};

export const useWantedPagesStore = create<WantedPages>((set) => ({
  addresses: {},
  want: (sessionId, address) =>
    set(({ addresses }) => ({ addresses: { ...addresses, [sessionId]: address } })),
}));

export const wantedPage = 'wanted';
