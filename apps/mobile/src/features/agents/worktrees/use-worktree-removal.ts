import { plural, t } from '@lingui/core/macro';
import type { AgentSession, AgentWorktreeRemoval } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { inAList } from '@/sentences/in-a-list';

import { namedFirst } from '../text/named-first';

import { useRemoveWorktree } from './worktree-queries';

function ignoredText({ ignored, ignoredCount }: AgentWorktreeRemoval): string | undefined {
  if (ignoredCount === 0) return undefined;
  const names = namedFirst(ignored, ignoredCount);
  return plural(ignoredCount, {
    one: `Git ignores ${names}, so it is in no commit.`,
    other: `Git ignores ${names}, so they are in no commit.`,
  });
}

export function whatIsLost(left: AgentWorktreeRemoval): string {
  const { files, commits } = left;
  const changed = plural(files, {
    one: '# file with changes that are not committed',
    other: '# files with changes that are not committed',
  });
  const onNoBranch = plural(commits, {
    one: '# commit that is on no branch',
    other: '# commits that are on no branch',
  });
  const parts = [...(files > 0 ? [changed] : []), ...(commits > 0 ? [onNoBranch] : [])];
  const holds = parts.length > 0 ? t`It holds ${inAList(parts)}.` : undefined;
  return [holds, ignoredText(left), t`This cannot be undone.`].filter(Boolean).join(' ');
}

export function useWorktreeRemoval(session: AgentSession) {
  const { mutate, isPending } = useRemoveWorktree(session);
  const askForMore = async (left: AgentWorktreeRemoval) => {
    if (left.removed) return;
    const sure = await confirm({
      title: t`Remove it with its changes?`,
      message: whatIsLost(left),
      confirmLabel: t`Remove everything`,
      icon: 'delete',
      because: 'lost',
    });
    if (sure) mutate(true);
  };
  const askAndRemove = async () => {
    const sure = await confirm({
      title: t`Remove the worktree?`,
      message: t`Its folder is deleted from the computer and the session cannot continue. The branch stays when it has commits of its own.`,
      confirmLabel: t`Remove`,
      icon: 'delete',
      because: 'lost',
    });
    if (sure) mutate(false, { onSuccess: (left) => void askForMore(left) });
  };
  return { askAndRemove, isPending };
}
