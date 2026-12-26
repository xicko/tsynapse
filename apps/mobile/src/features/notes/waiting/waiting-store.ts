import { create } from 'zustand';

import { newId } from '@/features/files/transfers/transfer';
import { storage } from '@/storage/storage';

const prefix = 'waiting-note/';
const keptFor = 30 * 24 * 60 * 60 * 1_000;

export const mostWaiting = 100;

export type WaitingNote = {
  readonly id: string;
  readonly hubUrl: string;
  readonly body: string;
  readonly writtenAt: number;
  readonly problem?: string;
};

type WaitingState = {
  readonly notes: readonly WaitingNote[];
  readonly sentAs: ReadonlyMap<string, string>;
  readonly away: boolean;
  readonly add: (hubUrl: string, body: string) => void;
  readonly refuse: (id: string, problem: string) => void;
  readonly tryAgain: (id: string) => void;
  readonly remove: (id: string) => void;
  readonly bringBack: (note: WaitingNote) => void;
  readonly settle: (id: string, noteId: string) => void;
  readonly setAway: (away: boolean) => void;
};

function isWaiting(value: unknown): value is WaitingNote {
  if (typeof value !== 'object' || value === null) return false;
  const { id, hubUrl, body, writtenAt } = value as Partial<Record<string, unknown>>;
  return (
    [id, hubUrl, body].every((text) => typeof text === 'string') &&
    typeof writtenAt === 'number' &&
    Date.now() - writtenAt < keptFor
  );
}

function read(key: string): readonly WaitingNote[] {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    if (isWaiting(value)) return [value];
  } catch {
    storage.delete(key);
    return [];
  }
  storage.delete(key);
  return [];
}

function inOrder(one: WaitingNote, other: WaitingNote): number {
  return one.writtenAt - other.writtenAt || (one.id < other.id ? -1 : 1);
}

export function savedWaiting(): readonly WaitingNote[] {
  return storage
    .getAllKeys()
    .filter((key) => key.startsWith(prefix))
    .flatMap(read)
    .sort(inOrder);
}

function save(note: WaitingNote): void {
  storage.set(prefix + note.id, JSON.stringify(note));
}

export function isStillSaved(id: string): boolean {
  return storage.contains(prefix + id);
}

export const useWaitingStore = create<WaitingState>((set, get) => {
  const replace = (id: string, change: (note: WaitingNote) => WaitingNote) => {
    const notes = get().notes.map((note) => (note.id === id ? change(note) : note));
    const changed = notes.find((note) => note.id === id);
    if (changed) save(changed);
    set({ notes });
  };
  return {
    notes: savedWaiting(),
    sentAs: new Map(),
    away: false,
    add: (hubUrl, body) => {
      const last = get().notes.at(-1)?.writtenAt ?? 0;
      const writtenAt = Math.max(Date.now(), last + 1);
      const note: WaitingNote = { id: newId('note'), hubUrl, body, writtenAt };
      save(note);
      set(({ notes }) => ({ notes: [...notes, note] }));
    },
    refuse: (id, problem) => replace(id, (note) => ({ ...note, problem })),
    tryAgain: (id) => replace(id, ({ problem: _, ...note }) => note),
    remove: (id) => {
      storage.delete(prefix + id);
      set(({ notes }) => ({ notes: notes.filter((note) => note.id !== id) }));
    },
    bringBack: (note) => {
      save(note);
      set(({ notes }) => ({ notes: [...notes, note].sort(inOrder) }));
    },
    settle: (id, noteId) => {
      set(({ sentAs }) => ({ sentAs: new Map([...sentAs, [noteId, id]]) }));
      get().remove(id);
    },
    setAway: (away) => {
      if (get().away !== away) set({ away });
    },
  };
});
