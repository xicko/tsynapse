import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import type { TerminalSize } from './connection/terminal-connection';

export const smallestText = 9;
export const largestText = 24;
const usualText = 13;

type TerminalState = {
  readonly textSize: number;
  readonly screenReader: boolean;
  readonly outlivesNode: boolean;
  readonly lastSize: TerminalSize | null;
  readonly setTextSize: (textSize: number) => void;
  readonly setScreenReader: (screenReader: boolean) => void;
  readonly setOutlivesNode: (outlivesNode: boolean) => void;
  readonly rememberSize: (lastSize: TerminalSize) => void;
};

function savedTextSize(): number {
  const saved = storage.getNumber(storageKeys.terminalTextSize) ?? usualText;
  return saved >= smallestText && saved <= largestText ? Math.round(saved) : usualText;
}

export const useTerminalStore = create<TerminalState>((set) => ({
  textSize: savedTextSize(),
  screenReader: storage.getBoolean(storageKeys.terminalScreenReader) ?? false,
  outlivesNode: storage.getBoolean(storageKeys.terminalOutlivesNode) ?? true,
  lastSize: null,
  setTextSize: (wanted) => {
    const textSize = Math.max(smallestText, Math.min(largestText, wanted));
    storage.set(storageKeys.terminalTextSize, textSize);
    set({ textSize });
  },
  setScreenReader: (screenReader) => {
    storage.set(storageKeys.terminalScreenReader, screenReader);
    set({ screenReader });
  },
  setOutlivesNode: (outlivesNode) => {
    storage.set(storageKeys.terminalOutlivesNode, outlivesNode);
    set({ outlivesNode });
  },
  rememberSize: (lastSize) => set({ lastSize }),
}));

export function likelySize(window: { width: number; height: number }): TerminalSize {
  const { lastSize, textSize } = useTerminalStore.getState();
  if (lastSize) return lastSize;
  const columns = Math.floor((window.width - 22) / (textSize * 0.6));
  const rows = Math.floor((window.height * 0.6) / (textSize * 1.2));
  return {
    columns: Math.max(20, Math.min(1000, columns)),
    rows: Math.max(5, Math.min(1000, rows)),
  };
}
