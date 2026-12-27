import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage } from '@/storage/storage';

import type { Trouble } from './on-device/types';

const prefix = 'voice/';
export const keptFor = 30 * 24 * 60 * 60 * 1_000;

const reasons = [
  'away',
  'closed',
  'broken',
  'taken_back',
  'wordless',
  'cut',
  'busy',
  'no_english',
  'failed',
] as const satisfies readonly (Trouble | 'away' | 'closed' | 'broken' | 'taken_back')[];

export type Reason = (typeof reasons)[number];

export type Recording = {
  readonly id: string;
  readonly parts: number;
  readonly millis: number;
  readonly reason: Reason;
  readonly cancelled: boolean;
  readonly changedAt: number;
};

export type Doing =
  | { readonly name: 'starting'; readonly isNew: boolean }
  | { readonly name: 'stopping' | 'recognizing' }
  | { readonly name: 'recording'; readonly isDeaf: boolean };

export type Note = 'impossible' | 'needs_english' | 'refused' | 'blocked';

type ByDraft<Value> = Readonly<Record<string, Value>>;

type RecordingState = {
  readonly byDraft: ByDraft<Recording>;
  readonly doing: ByDraft<Doing>;
  readonly seconds: ByDraft<number>;
  readonly notes: ByDraft<Note>;
  readonly keep: (draft: string, recording: Omit<Recording, 'changedAt'>) => void;
  readonly forget: (draft: string) => void;
  readonly tell: (draft: string, doing: Doing) => void;
  readonly count: (draft: string, seconds: number) => void;
  readonly settle: (draft: string) => void;
  readonly note: (draft: string, note: Note | undefined) => void;
};

function without<Value>(all: ByDraft<Value>, draft: string): ByDraft<Value> {
  const { [draft]: _, ...others } = all;
  return others;
}

function isRecording(value: unknown): value is Recording {
  if (typeof value !== 'object' || value === null) return false;
  const { id, parts, millis, reason, cancelled, changedAt } = value as Partial<
    Record<string, unknown>
  >;
  return (
    typeof id === 'string' &&
    [parts, millis, changedAt].every((number) => typeof number === 'number') &&
    reasons.some((known) => known === reason) &&
    typeof cancelled === 'boolean'
  );
}

function read(key: string): Recording | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? 'null');
    return isRecording(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

export function savedRecordings(): ByDraft<Recording> {
  const found: Record<string, Recording> = {};
  for (const key of storage.getAllKeys().filter((name) => name.startsWith(prefix))) {
    const recording = read(key);
    if (recording) found[key.slice(prefix.length)] = recording;
    else storage.delete(key);
  }
  return found;
}

export const useRecordingStore = create<RecordingState>((set) => ({
  byDraft: savedRecordings(),
  doing: {},
  seconds: {},
  notes: {},
  keep: (draft, kept) => {
    const recording: Recording = { ...kept, changedAt: Date.now() };
    storage.set(prefix + draft, JSON.stringify(recording));
    set(({ byDraft }) => ({ byDraft: { ...byDraft, [draft]: recording } }));
  },
  forget: (draft) => {
    storage.delete(prefix + draft);
    set(({ byDraft }) => ({ byDraft: without(byDraft, draft) }));
  },
  tell: (draft, doing) => set((state) => ({ doing: { ...state.doing, [draft]: doing } })),
  count: (draft, passed) => set(({ seconds }) => ({ seconds: { ...seconds, [draft]: passed } })),
  settle: (draft) =>
    set(({ doing, seconds }) => ({
      doing: without(doing, draft),
      seconds: without(seconds, draft),
    })),
  note: (draft, note) =>
    set(({ notes }) => ({
      notes: note ? { ...notes, [draft]: note } : without(notes, draft),
    })),
}));

readAgainWhenHubMoves(() => useRecordingStore.setState({ byDraft: savedRecordings() }));
