import type { AgentSession } from '@tsynapse/api';
import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage, storageKeys } from '@/storage/storage';
import { isRecord } from '@/storage/is-record';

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

readAgainWhenHubMoves(() => useSeenStore.setState({ byHub: savedSeen() }));

export function hasNews(session: AgentSession, seen: Seen | undefined): boolean {
  const { id, lastSequence, seenThrough = 0 } = session;
  const here = seen?.sequences[id];
  if (here !== undefined || seenThrough > 0) return lastSequence > Math.max(here ?? 0, seenThrough);
  if (!seen) return false;
  return Date.parse(session.updatedAt) > seen.since;
}
