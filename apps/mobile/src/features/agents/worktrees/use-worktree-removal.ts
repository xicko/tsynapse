import type { AgentSession, AgentWorktreeRemoval } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { useRemoveWorktree } from './worktree-queries';

function countOf(count: number, one: string, many: string): string | undefined {
  if (count === 0) return undefined;
  return count === 1 ? `1 ${one}` : `${count.toLocaleString('en')} ${many}`;
}

export function whatIsLost({ files, commits }: AgentWorktreeRemoval): string {
  const parts = [
    countOf(
      files,
      'file with changes that are not committed',
      'files with changes that are not committed',
    ),
    countOf(commits, 'commit that is on no branch', 'commits that are on no branch'),
  ].filter((part) => part !== undefined);
  return `It holds ${parts.join(' and ')}. Nobody can bring them back.`;
}

export function useWorktreeRemoval(session: AgentSession) {
  const { mutate, isPending } = useRemoveWorktree(session);
  const askForMore = async (left: AgentWorktreeRemoval) => {
    if (left.removed) return;
    const sure = await confirm({
      title: 'Remove it with its changes?',
      message: whatIsLost(left),
      confirmLabel: 'Remove everything',
      destroys: true,
    });
    if (sure) mutate(true);
  };
  const askAndRemove = async () => {
    const sure = await confirm({
      title: 'Remove the worktree?',
      message:
        'Its folder is deleted from the computer and the session cannot go on. The branch stays when it has commits of its own.',
      confirmLabel: 'Remove',
      destroys: true,
    });
    if (sure) mutate(false, { onSuccess: (left) => void askForMore(left) });
  };
  return { askAndRemove, isPending };
}
