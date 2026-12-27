import type { AgentSession } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { isRunning } from '../overview/arrange-sessions';
import { revealHidden } from '../text/plain-text';

import { useDeleteSession } from './removal-queries';

export const stopFirst = 'Stop the agent first';

function filesText({ question, worktree }: AgentSession): string {
  if (question) {
    return 'The folder that was made for this question goes too, with every file in it. Files in other places stay as they are.';
  }
  return worktree?.directory && !worktree.removed
    ? `Its worktree goes too, unless something in it would be lost. Then it stays in ${revealHidden(worktree.directory)}.`
    : 'The files it changed stay as they are.';
}

const starsText = ({ artifacts }: AgentSession): string =>
  artifacts?.starred ? ' What has a star in it goes too.' : '';

export function useSessionRemoval(session: AgentSession) {
  const removal = useDeleteSession(session);
  const askAndRemove = async (goOn?: () => void) => {
    const sure = await confirm({
      title: 'Delete this session?',
      message: `What the agent said and did in "${revealHidden(session.title)}" is deleted from the hub.${starsText(session)} ${filesText(session)}`,
      confirmLabel: 'Delete',
      icon: 'delete',
      destroys: true,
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
