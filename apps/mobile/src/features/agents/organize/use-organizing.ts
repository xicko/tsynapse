import { t } from '@lingui/core/macro';
import type { AgentSession, ChangeSessionInputBody } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { isPinned, isRunning } from '../overview/arrange-sessions';
import { stopFirst } from '../sessions/use-session-removal';

import { useOrganizeSession } from './organize-queries';

export function useOrganizing(session: AgentSession) {
  const { mutateAsync, isPending } = useOrganizeSession(session);
  const pinned = isPinned(session);
  const archived = session.archived === true;
  const knowsArchive = session.archived !== undefined;

  const change = (body: ChangeSessionInputBody, onSaved?: () => void) =>
    void mutateAsync(body).then(onSaved, (error: unknown) => showFailure(t`Not saved`, error));
  const takeBack = () => change({ archived: false });

  return {
    pinned,
    archived,
    knowsArchive,
    changing: isPending,
    archiveBlocked: !archived && isRunning(session) ? stopFirst : undefined,
    togglePinned: () => change(knowsArchive ? { pinned: !pinned } : { kept: !pinned }),
    toggleArchived: () => {
      if (archived) takeBack();
      else {
        change({ archived: true }, () =>
          showToast({
            title: t`Archived`,
            message: revealHidden(session.title),
            action: { label: t`Undo`, onPress: takeBack },
          }),
        );
      }
    },
    move: () => void openSheet('move-session-sheet', { sessionId: session.id }),
    lead: () =>
      change({ role: 'manager' }, () =>
        showToast({
          title: t`It is the manager now`,
          message: t`The manager before stays on the page of the project.`,
        }),
      ),
    rename: () => void openSheet('session-name-sheet', { sessionId: session.id }),
  };
}
