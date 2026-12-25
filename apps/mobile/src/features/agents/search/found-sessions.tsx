import { EmptyState } from '@tsynapse/ui';

import { isMissing } from '@/hub/is-missing';
import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';

import { ListedSession } from '../overview/listed-session';

import { useSessionSearch } from './search-queries';

type FoundSessionsProps = { readonly search: string; readonly sessions: ShownItem };

export function FoundSessions({ search, sessions }: FoundSessionsProps) {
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
        <ListedSession session={session} shown={sessions.isShown(session.id)} excerpt={excerpt} />
      )}
    />
  );
}
