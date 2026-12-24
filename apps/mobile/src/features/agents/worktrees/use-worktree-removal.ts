import type { AgentSession, AgentWorktreeRemoval } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { revealHidden } from '../text/plain-text';

import { useRemoveWorktree } from './worktree-queries';

function countOf(count: number, one: string, many: string): string | undefined {
  if (count === 0) return undefined;
  return count === 1 ? `1 ${one}` : `${count.toLocaleString('en')} ${many}`;
}

const named = 5;

function joined(parts: readonly string[]): string {
  return parts.length < 2
    ? parts.join('')
    : `${parts.slice(0, -1).join(', ')} and ${parts.at(-1) ?? ''}`;
}

function ignoredText({ ignored, ignoredCount }: AgentWorktreeRemoval): string | undefined {
  if (ignoredCount === 0) return undefined;
  const shown = ignored.slice(0, named).map(revealHidden);
  const more = ignoredCount - shown.length;
  const files = joined(more > 0 ? [...shown, `${more.toLocaleString('en')} more`] : shown);
  return `Git ignores ${files}, so ${ignoredCount === 1 ? 'it is' : 'they are'} in no commit.`;
}

export function whatIsLost(left: AgentWorktreeRemoval): string {
  const { files, commits } = left;
  const parts = [
    countOf(
      files,
      'file with changes that are not committed',
      'files with changes that are not committed',
    ),
    countOf(commits, 'commit that is on no branch', 'commits that are on no branch'),
  ].filter((part) => part !== undefined);
  const holds = parts.length > 0 ? `It holds ${joined(parts)}.` : undefined;
  return [holds, ignoredText(left), 'This cannot be undone.'].filter(Boolean).join(' ');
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
