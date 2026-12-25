import { EmptyState } from '@tsynapse/ui';

import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';

import { ListedSession } from '../overview/listed-session';

import { useArchivedSessions } from './organize-queries';

export function ArchivedSessions({ sessions }: { readonly sessions: ShownItem }) {
  const query = useArchivedSessions();
  if (query.data?.some(({ archived }) => archived === undefined)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which has no archive yet."
      />
    );
  }
  return (
    <QueryList
      query={query}
      loading="Loading the archive…"
      failed="Could not load the archive"
      empty={{
        title: 'Nothing is archived',
        message: 'Hold an agent in the list and choose “Archive” to put it here.',
      }}
      keyOf={({ id }) => id}
      renderItem={(session) => (
        <ListedSession session={session} shown={sessions.isShown(session.id)} />
      )}
    />
  );
}
