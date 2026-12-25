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

function noteOn(error: unknown, what: 'commands' | 'files'): Found {
  if (!error) return { items: [], note: `Looking for ${what}…` };
  const note = isMissing(error)
    ? `Update the hub to see the ${what} before the start.`
    : `The ${what} could not be loaded.`;
  return { items: [], note };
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
  return data ? { items: commandsLike(data.items, token.query) } : noteOn(error, 'commands');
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
  return data ? { items: data.items.map(fileSuggestion) } : noteOn(error, 'files');
}

export function useFound(place: SuggestionPlace | undefined, token: Token | undefined): Found {
  const provider = useProviderAt(place);
  const offeredToken = token && isOffered(provider, `${token.kind}s`) ? token : undefined;
  const commands = useCommands({ place, token: offeredToken });
  const files = useFiles({ place, token: offeredToken });
  if (token && !place) return { items: [], note: `Pick a folder below to see its ${token.kind}s.` };
  return offeredToken?.kind === 'command' ? commands : files;
}
