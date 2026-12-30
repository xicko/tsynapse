import { t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';

import { isRunning } from '../overview/arrange-sessions';
import { sessionName } from '../session-name';

import { useDeleteSession } from './removal-queries';

export const stopFirst = t`Stop the agent first`;

function filesText({ question, worktree }: AgentSession): string {
  if (question) {
    return t`The folder that was made for this question is deleted, too, with every file in it. Files in other places stay as they are.`;
  }
  return worktree?.directory && !worktree.removed
    ? t`Its worktree is deleted, too, unless something in it would be lost. Then it stays in ${{ folder: revealHidden(worktree.directory) }}.`
    : t`The files it changed stay as they are.`;
}

const starsText = ({ artifacts }: AgentSession): string =>
  artifacts?.starred ? t`What has a star in it is deleted, too.` : '';

export function useSessionRemoval(session: AgentSession) {
  const removal = useDeleteSession(session);
  const askAndRemove = async (goOn?: () => void) => {
    const title = sessionName(session);
    const sure = await confirm({
      title: t`Delete this session?`,
      message: [
        t`What the agent said and did in "${title}" is deleted from the hub.`,
        starsText(session),
        filesText(session),
      ]
        .filter(Boolean)
        .join(' '),
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (sure) removal.mutate(goOn);
  };
  return {
    possible: session.kept !== undefined,
    blocked: isRunning(session) ? stopFirst : undefined,
    askAndRemove,
    removing: removal.isPending,
  };
}
