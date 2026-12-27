import { create } from 'zustand';

type LiveArguments = {
  readonly byTerminal: Readonly<Record<string, readonly string[]>>;
  readonly remember: (terminalId: string, words: readonly string[]) => void;
};

export const useLiveArgumentsStore = create<LiveArguments>((set) => ({
  byTerminal: {},
  remember: (terminalId, words) =>
    set(({ byTerminal }) => ({ byTerminal: { ...byTerminal, [terminalId]: words } })),
}));
