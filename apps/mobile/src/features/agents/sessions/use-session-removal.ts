import type { AgentSession } from '@tsynapse/api';
import { Bookmark, BookmarkMinus, Trash2 } from '@tamagui/lucide-icons';
import { confirm, type MenuItem } from '@tsynapse/ui';

import { leaveShown } from '@/navigation/details/leave-shown';

import { isRunning } from '../overview/arrange-sessions';
import { revealHidden } from '../text/plain-text';

import { useDeleteSession, useKeepSession } from './removal-queries';

export const stopFirst = 'Stop the agent first';

function filesText({ worktree }: AgentSession): string {
  return worktree?.directory && !worktree.removed
    ? `Its worktree goes too, unless something in it would be lost. Then it stays in ${revealHidden(worktree.directory)}.`
    : 'The files it changed stay as they are.';
}

export function useSessionRemoval(session: AgentSession) {
  const removal = useDeleteSession(session);
  const keep = useKeepSession(session);
  const askAndRemove = async (goOn?: () => void) => {
    const sure = await confirm({
      title: 'Delete this session?',
      message: `What the agent said and did in "${revealHidden(session.title)}" is deleted from the hub. ${filesText(session)}`,
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (sure) removal.mutate(goOn);
  };
  return {
    possible: session.kept !== undefined,
    blocked: isRunning(session) ? stopFirst : undefined,
    kept: session.kept === true,
    toggleKept: () => keep.mutate(session.kept !== true),
    changing: keep.isPending,
    askAndRemove,
    removing: removal.isPending,
  };
}

export function useSessionMenu(session: AgentSession, shown = false): readonly MenuItem[] {
  const { possible, blocked, kept, toggleKept, askAndRemove } = useSessionRemoval(session);
  if (!possible) return [];
  return [
    {
      name: 'keep',
      label: kept ? 'Do not keep for ever' : 'Keep for ever',
      icon: kept ? BookmarkMinus : Bookmark,
      run: toggleKept,
    },
    {
      name: 'delete',
      label: 'Delete',
      icon: Trash2,
      danger: true,
      blocked,
      run: () => void askAndRemove(shown ? leaveShown() : undefined),
    },
  ];
}
