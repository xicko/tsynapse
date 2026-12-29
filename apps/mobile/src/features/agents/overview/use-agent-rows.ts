import { t } from '@lingui/core/macro';
import { useIsFocused } from 'expo-router';
import { useState } from 'react';

import { isMissing } from '@/hub/is-missing';
import { hubNeedsUpdate } from '@/hub/needs-update';
import { withData, withRows } from '@/queries/with-data';

import { useComputersWithAgents } from '../conversations/computers-with-agents';
import { shortestSearch } from '../conversations/conversation-queries';
import { useSessionSearch } from '../search/search-queries';
import { useComputers } from '../use-computers';

import { foundRows, overviewRows, type OverviewRow } from './overview-rows';
import { hasInItsNames, useTmuxAgents } from './tmux-agents';
import { useOverview } from './use-overview';

type RowsOptions = {
  readonly search: string;
  readonly columns: number;
  readonly now: number;
  readonly shown: string | undefined;
};

const allAgents = {
  loading: t`Loading agents…`,
  failed: t`Could not load agents`,
  empty: {
    title: t`No agents yet`,
    message: t`Start Claude Code or Codex on any of your computers and follow it from here.`,
  },
} as const;

const idle = { fetchStatus: 'idle' } as const;
const hitsAtFirst = 6;

export function useAgentRows({ search, columns, now, shown }: RowsOptions) {
  const { query, recent, loadNextPage } = useOverview(now, shown);
  const found = useSessionSearch(search);
  const computers = useComputers();
  const tmuxAgents = useTmuxAgents(useIsFocused());
  const hosts = useComputersWithAgents();
  const [opened, setOpened] = useState('');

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
    const rows = query.data && overviewRows(query.data, hasNextPage ? [] : tmuxAgents, columns);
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
    title: t`No agent found`,
    message: t`No title, folder, computer or message has all of “${search}”.`,
    isPlain: true,
  };
  const page = { listId: `found ${columns}`, loading: t`Searching…`, failed: t`Could not search` };
  if (isTooOld)
    return { ...page, empty: { ...hubNeedsUpdate, isPlain: true }, query: withRows(found, []) };
  const asksComputers = hosts.length > 0 && search.length >= shortestSearch;
  const { data: hits } = found;
  if (!hits || !asksComputers) {
    return {
      ...page,
      empty: nobody,
      query: withRows(found, hits && foundRows(hits, named, columns)),
    };
  }
  const first = Math.max(hitsAtFirst, columns);
  const isCut = opened !== search && (hits.length > first || found.hasNextPage);
  const agents = foundRows(isCut ? hits.slice(0, first) : hits, named, columns);
  const none: OverviewRow = {
    kind: 'heading',
    key: 'nobody',
    title: nobody.title,
    note: nobody.message,
  };
  const more: OverviewRow = {
    kind: 'more',
    key: 'more',
    title: t`Show more agents`,
    show: () => setOpened(search),
  };
  const computersToAsk: OverviewRow = { kind: 'computers', key: 'computers', hosts, words: search };
  const rows = [
    ...(agents.length > 0 ? agents : [none]),
    ...(isCut ? [more] : []),
    ...(isCut || !found.hasNextPage ? [computersToAsk] : []),
  ];
  const answer = withRows(found, rows);
  return {
    ...page,
    empty: nobody,
    query: isCut ? { ...answer, hasNextPage: false } : answer,
  };
}
