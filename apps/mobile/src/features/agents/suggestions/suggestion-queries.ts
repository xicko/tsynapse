import type { Api } from '@tsynapse/api';

import { unwrap } from '@/hub/unwrap';

import type { SuggestionPlace } from './place';

const mostFiles = 20;

export function commandsAt(api: Api, place: SuggestionPlace, signal: AbortSignal) {
  const { sessionId, nodeId, provider, directory } = place;
  if (sessionId === undefined) {
    const query = { nodeId, provider, directory };
    return unwrap(api.GET('/agent-commands', { params: { query }, signal }));
  }
  const path = { sessionId };
  return unwrap(api.GET('/agent-sessions/{sessionId}/commands', { params: { path }, signal }));
}

export function filesAt(api: Api, place: SuggestionPlace, query: string, signal: AbortSignal) {
  const { sessionId, nodeId, provider, directory } = place;
  const search = { query, limit: mostFiles };
  if (sessionId === undefined) {
    const params = { query: { nodeId, provider, directory, ...search } };
    return unwrap(api.GET('/agent-files', { params, signal }));
  }
  const params = { path: { sessionId }, query: search };
  return unwrap(api.GET('/agent-sessions/{sessionId}/files', { params, signal }));
}
