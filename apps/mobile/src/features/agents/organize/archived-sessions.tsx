import { t } from '@lingui/core/macro';
import type { ReactElement } from 'react';

import { NeedsUpdate } from '@/components/needs-update';
import type { ShownItem } from '@/navigation/details/shown-item';
import { QueryList } from '@/queries/query-list';

import { ListedSession } from '../overview/listed-session';
import { SessionShape } from '../overview/session-shape';
import { useHiddenProjects } from '../projects/project-queries';

import { useArchivedSessions } from './organize-queries';

type ArchivedSessionsProps = { readonly sessions: ShownItem; readonly above: ReactElement };

export function ArchivedSessions({ sessions, above }: ArchivedSessionsProps) {
  const query = useArchivedSessions();
  useHiddenProjects(true);
  if (query.data?.some(({ archived }) => archived === undefined)) {
    return <NeedsUpdate />;
  }
  return (
    <QueryList
      query={query}
      header={above}
      headerWaits
      loading={t`Loading the archive…`}
      shape={<SessionShape />}
      failed={t`Could not load the archive`}
      empty={{
        title: t`Nothing is archived`,
        message: t`“Archive” in the menu of an agent puts it here.`,
      }}
      keyOf={({ id }) => id}
      renderItem={(session) => (
        <ListedSession session={session} shown={sessions.isShown(session.id)} />
      )}
    />
  );
}
