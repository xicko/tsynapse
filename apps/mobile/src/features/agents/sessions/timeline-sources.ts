import type { AgentEvent, Api } from '@tsynapse/api';
import type { QueryKey } from '@tanstack/react-query';

import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';

type Range = {
  readonly after: number;
  readonly limit: number;
  readonly steps: 'short' | 'whole';
};

type Kept = { readonly lastSequence: number; readonly removedThrough?: number };

export type TimelineSource = {
  readonly id: string;
  readonly keyFrom: (from: number | undefined) => QueryKey;
  readonly look: (api: Api, signal: AbortSignal) => Promise<Kept>;
  readonly read: (
    api: Api,
    query: Range,
    signal: AbortSignal,
  ) => Promise<{ readonly items: readonly AgentEvent[] }>;
};

export function eventsOfSession(sessionId: string): TimelineSource {
  const path = { sessionId };
  return {
    id: sessionId,
    keyFrom: (from) =>
      from === undefined ? agentKeys.events(sessionId) : agentKeys.eventsFrom(sessionId, from),
    look: (api, signal) =>
      unwrap(api.GET('/agent-sessions/{sessionId}', { params: { path }, signal })),
    read: (api, query, signal) =>
      unwrap(api.GET('/agent-sessions/{sessionId}/events', { params: { path, query }, signal })),
  };
}

export function eventsOfHelper(sessionId: string, helperId: string): TimelineSource {
  const path = { sessionId, helperId };
  return {
    id: helperId,
    keyFrom: () => agentKeys.helperEvents(sessionId, helperId),
    look: (api, signal) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/helpers/{helperId}', { params: { path }, signal }),
      ),
    read: (api, query, signal) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/helpers/{helperId}/events', {
          params: { path, query },
          signal,
        }),
      ),
  };
}
