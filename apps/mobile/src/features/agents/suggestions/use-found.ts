import { t } from '@lingui/core/macro';
import { keepPreviousData, skipToken, useQuery } from '@tanstack/react-query';

import { useSettled } from '@/components/use-settled';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';

import { agentKeys } from '../keys';
import { isOffered, useProviderAt } from '../use-providers';

import { keyOfPlace, type SuggestionPlace } from './place';
import { commandsLike, fileSuggestion, type Suggestion } from './suggestion';
import { commandsAt, filesAt } from './suggestion-queries';
import type { Token } from './token';

const commandsLastFor = 2 * 60_000;
const filesLastFor = 10_000;
const pauseBeforeSearch = 100;

export type Found = { readonly items: readonly Suggestion[]; readonly note?: string };

const nothing: Found = { items: [] };

type Wanted = { readonly place: SuggestionPlace | undefined; readonly token: Token | undefined };

const notes = {
  command: {
    looking: t`Looking for commands…`,
    older: t`Update the hub to see the commands before the start.`,
    failed: t`The commands could not be loaded.`,
    noFolder: t`Pick a folder below to see its commands.`,
  },
  file: {
    looking: t`Looking for files…`,
    older: t`Update the hub to see the files before the start.`,
    failed: t`The files could not be loaded.`,
    noFolder: t`Pick a folder below to see its files.`,
  },
} as const;

function noteOn(error: unknown, kind: Token['kind']): Found {
  const { looking, older, failed } = notes[kind];
  if (!error) return { items: [], note: looking };
  return { items: [], note: isMissing(error) ? older : failed };
}

function useCommands({ place, token }: Wanted): Found {
  const { api } = useHub();
  const isWanted = token?.kind === 'command';
  const { data, error } = useQuery({
    queryKey: agentKeys.commands(place ? keyOfPlace(place) : []),
    queryFn: place ? ({ signal }) => commandsAt(api, place, signal) : skipToken,
    staleTime: commandsLastFor,
    enabled: isWanted,
  });
  if (!isWanted) return nothing;
  return data ? { items: commandsLike(data.items, token.query) } : noteOn(error, 'command');
}

function useFiles({ place, token }: Wanted): Found {
  const { api } = useHub();
  const isWanted = token?.kind === 'file';
  const query = useSettled(isWanted ? token.query : '', pauseBeforeSearch);
  const { data, error } = useQuery({
    queryKey: agentKeys.files(place ? keyOfPlace(place) : [], query),
    queryFn: place ? ({ signal }) => filesAt(api, place, query, signal) : skipToken,
    staleTime: filesLastFor,
    placeholderData: keepPreviousData,
    enabled: isWanted,
  });
  if (!isWanted) return nothing;
  return data ? { items: data.items.map(fileSuggestion) } : noteOn(error, 'file');
}

export function useFound(place: SuggestionPlace | undefined, token: Token | undefined): Found {
  const provider = useProviderAt(place);
  const offeredToken = token && isOffered(provider, `${token.kind}s`) ? token : undefined;
  const commands = useCommands({ place, token: offeredToken });
  const files = useFiles({ place, token: offeredToken });
  if (token && !place) return { items: [], note: notes[token.kind].noFolder };
  return offeredToken?.kind === 'command' ? commands : files;
}
