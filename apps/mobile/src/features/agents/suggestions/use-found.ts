import type { AgentSession } from '@tsynapse/api';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

import { useSettled } from '@/components/use-settled';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { isOffered, useSessionProvider } from '../use-providers';

import { commandsLike, fileSuggestion, type Suggestion } from './suggestion';
import type { Token } from './token';

const commandsLastFor = 2 * 60_000;
const filesLastFor = 10_000;
const pauseBeforeSearch = 100;
const mostFiles = 20;

export type Found = { readonly items: readonly Suggestion[]; readonly note?: string };

const nothing: Found = { items: [] };

type Wanted = { readonly session: AgentSession; readonly token: Token | undefined };

function useCommands({ session, token }: Wanted): Found {
  const { api } = useHub();
  const isWanted = token?.kind === 'command';
  const { data, isError } = useQuery({
    queryKey: agentKeys.commands(session.id),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/commands', {
          params: { path: { sessionId: session.id } },
          signal,
        }),
      ),
    staleTime: commandsLastFor,
    enabled: isWanted,
  });
  if (!isWanted) return nothing;
  if (data) return { items: commandsLike(data.items, token.query) };
  return {
    items: [],
    note: isError ? 'The commands could not be loaded.' : 'Looking for commands…',
  };
}

function useFiles({ session, token }: Wanted): Found {
  const { api } = useHub();
  const isWanted = token?.kind === 'file';
  const query = useSettled(isWanted ? token.query : '', pauseBeforeSearch);
  const { data, isError } = useQuery({
    queryKey: agentKeys.files(session.id, query),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/files', {
          params: { path: { sessionId: session.id }, query: { query, limit: mostFiles } },
          signal,
        }),
      ),
    staleTime: filesLastFor,
    placeholderData: keepPreviousData,
    enabled: isWanted,
  });
  if (!isWanted) return nothing;
  if (data) return { items: data.items.map(fileSuggestion) };
  return { items: [], note: isError ? 'The files could not be loaded.' : 'Looking for files…' };
}

export function useFound(session: AgentSession, token: Token | undefined): Found {
  const provider = useSessionProvider(session);
  const offeredToken = token && isOffered(provider, `${token.kind}s`) ? token : undefined;
  const commands = useCommands({ session, token: offeredToken });
  const files = useFiles({ session, token: offeredToken });
  return offeredToken?.kind === 'command' ? commands : files;
}
