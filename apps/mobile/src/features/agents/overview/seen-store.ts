import type { AgentSession } from '@tsynapse/api';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

const keptSessions = 500;

export type Seen = {
  readonly since: number;
  readonly sequences: Readonly<Record<string, number>>;
};

type SeenByHub = Readonly<Record<string, Seen>>;

type SeenState = {
  readonly byHub: SeenByHub;
  readonly begin: (hubUrl: string) => void;
  readonly look: (hubUrl: string, sessionId: string, sequence: number) => void;
};

function isRecord(value: unknown): value is Readonly<Record<string, unknown>> {
  return typeof value === 'object' && value !== null;
}

function isSeen(value: unknown): value is Seen {
  return isRecord(value) && typeof value['since'] === 'number' && isRecord(value['sequences']);
}

export function savedSeen(): SeenByHub {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.agentsSeen) ?? '{}');
    if (!isRecord(saved)) return {};
    return Object.fromEntries(
      Object.entries(saved).filter((entry): entry is [string, Seen] => isSeen(entry[1])),
    );
  } catch {
    return {};
  }
}

function newestOnly(sequences: Seen['sequences']): Seen['sequences'] {
  const entries = Object.entries(sequences);
  if (entries.length <= keptSessions) return sequences;
  return Object.fromEntries(entries.sort(([a], [b]) => (a < b ? 1 : -1)).slice(0, keptSessions));
}

export const useSeenStore = create<SeenState>((set, get) => {
  const save = (hubUrl: string, seen: Seen) => {
    const byHub = { ...get().byHub, [hubUrl]: seen };
    storage.set(storageKeys.agentsSeen, JSON.stringify(byHub));
    set({ byHub });
  };
  return {
    byHub: savedSeen(),
    begin: (hubUrl) => {
      if (!get().byHub[hubUrl]) save(hubUrl, { since: Date.now(), sequences: {} });
    },
    look: (hubUrl, sessionId, sequence) => {
      const seen = get().byHub[hubUrl] ?? { since: Date.now(), sequences: {} };
      if ((seen.sequences[sessionId] ?? 0) >= sequence) return;
      const sequences = newestOnly({ ...seen.sequences, [sessionId]: sequence });
      save(hubUrl, { ...seen, sequences });
    },
  };
});

export function hasNews(session: AgentSession, seen: Seen | undefined): boolean {
  if (!seen) return false;
  const looked = seen.sequences[session.id];
  if (looked !== undefined) return session.lastSequence > looked;
  return Date.parse(session.updatedAt) > seen.since;
}
