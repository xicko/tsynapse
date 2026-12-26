import type { AgentSession, ChangeSessionInputBody } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';

import { showFailure } from '@/hub/show-failure';
import { openSheet } from '@/sheets/open-sheet';

import { isPinned, isRunning } from '../overview/arrange-sessions';
import { stopFirst } from '../sessions/use-session-removal';
import { revealHidden } from '../text/plain-text';

import { useOrganizeSession } from './organize-queries';

export function useOrganizing(session: AgentSession) {
  const { mutate, isPending } = useOrganizeSession(session);
  const pinned = isPinned(session);
  const archived = session.archived === true;
  const knowsArchive = session.archived !== undefined;

  const change = (body: ChangeSessionInputBody, onSaved?: () => void) =>
    mutate(body, {
      onSuccess: onSaved,
      onError: (error) => showFailure('Not saved', error),
    });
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
            title: 'Archived',
            message: revealHidden(session.title),
            action: { label: 'Undo', onPress: takeBack },
          }),
        );
      }
    },
    move: () => void openSheet('move-session-sheet', { sessionId: session.id }),
    lead: () =>
      change({ role: 'manager' }, () =>
        showToast({
          title: 'It is the manager now',
          message: 'The one before stays on the page of the project.',
        }),
      ),
    rename: () => void openSheet('session-name-sheet', { sessionId: session.id }),
  };
}
