import { useIsFocused } from 'expo-router';

import { isMissing } from '@/hub/is-missing';
import { withData, withRows } from '@/queries/with-data';

import { useSessionSearch } from '../search/search-queries';
import { useComputers } from '../use-computers';

import { foundRows, overviewRows } from './overview-rows';
import { hasInItsNames, useTmuxAgents } from './tmux-agents';
import { useOverview } from './use-overview';

type RowsOptions = {
  readonly search: string;
  readonly columns: number;
  readonly now: number;
  readonly shown: string | undefined;
};

const allAgents = {
  loading: 'Loading agents…',
  failed: 'Could not load agents',
  empty: {
    title: 'No agents yet',
    message: 'Start Claude Code or Codex on any of your computers and follow it from here.',
  },
} as const;

const idle = { fetchStatus: 'idle' } as const;

const outdated = {
  title: 'The hub needs an update',
  message: 'It runs an older version of tsynapse, which cannot search agents yet.',
};

export function useAgentRows({ search, columns, now, shown }: RowsOptions) {
  const { query, recent, loadNextPage } = useOverview(now, shown);
  const found = useSessionSearch(search);
  const computers = useComputers();
  const tmuxAgents = useTmuxAgents(useIsFocused());

  if (search === '') {
    const { hasNextPage, isFetchingNextPage, isFetchNextPageError } = recent;
    const paging = {
      ...idle,
      ...{ hasNextPage, isFetchingNextPage, isFetchNextPageError },
      fetchNextPage: loadNextPage,
    };
    const refetch = async () => {
      await query.refetch();
      return idle;
    };
    const rows = query.data && overviewRows(query.data, tmuxAgents, columns);
    return {
      ...allAgents,
      listId: `all ${columns}`,
      query: { ...withData(query, rows), ...paging, refetch },
    };
  }
  const isTooOld = isMissing(found.error);
  const named = tmuxAgents.filter((item) =>
    hasInItsNames(item, computers.nameOf(item.session.nodeId), search),
  );
  const nobody = {
    title: 'No agent found',
    message: `No title, folder, computer or message has all of “${search}”.`,
  };
  return {
    listId: `found ${columns}`,
    loading: 'Searching…',
    failed: 'Could not search',
    empty: isTooOld ? outdated : nobody,
    query: withRows(found, isTooOld ? [] : found.data && foundRows(found.data, named, columns)),
  };
}
