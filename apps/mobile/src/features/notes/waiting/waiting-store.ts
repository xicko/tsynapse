import { create } from 'zustand';

import { newId } from '@/features/files/transfers/transfer';
import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage } from '@/storage/storage';

const toEveryone = 'waiting-note/';
const toOne = 'waiting-message/';
const keptFor = 30 * 24 * 60 * 60 * 1_000;

export const mostWaiting = 100;

export type WaitingNote = {
  readonly id: string;
  readonly hubUrl: string;
  readonly recipientId?: string;
  readonly body: string;
  readonly writtenAt: number;
  readonly problem?: string;
};

type WaitingState = {
  readonly notes: readonly WaitingNote[];
  readonly sentAs: ReadonlyMap<string, string>;
  readonly away: boolean;
  readonly add: (hubUrl: string, body: string, recipientId?: string, id?: string) => void;
  readonly refuse: (id: string, problem: string) => void;
  readonly tryAgain: (id: string) => void;
  readonly remove: (id: string) => void;
  readonly bringBack: (note: WaitingNote) => void;
  readonly settle: (id: string, noteId: string) => void;
  readonly setAway: (away: boolean) => void;
};

const placeOf = ({ id, recipientId }: Pick<WaitingNote, 'id' | 'recipientId'>) =>
  (recipientId === undefined ? toEveryone : toOne) + id;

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
    if (isWaiting(value) && placeOf(value) === key) return [value];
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
    .filter((key) => key.startsWith(toEveryone) || key.startsWith(toOne))
    .flatMap(read)
    .sort(inOrder);
}

function save(note: WaitingNote): void {
  storage.set(placeOf(note), JSON.stringify(note));
}

export function isStillSaved(note: WaitingNote): boolean {
  return storage.contains(placeOf(note));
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
    add: (hubUrl, body, recipientId, id = newId('note')) => {
      const last = get().notes.at(-1)?.writtenAt ?? 0;
      const writtenAt = Math.max(Date.now(), last + 1);
      const note: WaitingNote = {
        id,
        hubUrl,
        ...(recipientId === undefined ? {} : { recipientId }),
        body,
        writtenAt,
      };
      save(note);
      set(({ notes }) => ({ notes: [...notes, note] }));
    },
    refuse: (id, problem) => replace(id, (note) => ({ ...note, problem })),
    tryAgain: (id) => replace(id, ({ problem: _, ...note }) => note),
    remove: (id) => {
      for (const place of [toEveryone, toOne]) storage.delete(place + id);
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

readAgainWhenHubMoves(() => useWaitingStore.setState({ notes: savedWaiting() }));
