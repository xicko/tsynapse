import { EmptyState } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';
import { useNow } from '@/time/use-now';

import { hasNews, useSeenStore } from '../overview/seen-store';
import { SessionCard } from '../overview/session-card';
import { standstillOf } from '../standstill';
import { useComputers } from '../use-computers';

import { useSessionSearch } from './search-queries';

const minute = 60_000;

type FoundSessionsProps = { readonly search: string; readonly sessions: ShownItem };

export function FoundSessions({ search, sessions }: FoundSessionsProps) {
  const { hubUrl } = useHub();
  const now = useNow(minute);
  const computers = useComputers();
  const seen = useSeenStore((state) => state.byHub[hubUrl]);
  const query = useSessionSearch(search);

  if (isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which cannot search agents yet."
      />
    );
  }
  return (
    <QueryList
      query={query}
      loading="Searching…"
      failed="Could not search"
      empty={{
        title: 'No agent found',
        message: `No title, folder, computer or message has all of “${search}”.`,
      }}
      keyOf={({ session }) => session.id}
      renderItem={({ session, excerpt }) => (
        <SessionCard
          session={session}
          computer={computers.nameOf(session.nodeId)}
          standstill={standstillOf(session, computers.get(session.nodeId), now)}
          news={hasNews(session, seen)}
          now={now}
          shown={sessions.isShown(session.id)}
          excerpt={excerpt}
        />
      )}
    />
  );
}
