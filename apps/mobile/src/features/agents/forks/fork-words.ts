import { t } from '@lingui/core/macro';
import type { AgentForkPoint, AgentSession } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';

import { folderName, providerName } from '../names';

type Obstacle = NonNullable<AgentForkPoint['obstacle']>;

export function obstacleWords(
  obstacle: Obstacle,
  { provider }: AgentSession,
  computer: string,
): string {
  const agent = providerName(provider);
  switch (obstacle) {
    case 'working':
      return t`${agent} still works on this answer.`;
    case 'newest_only':
      return t`${agent} can only continue from its newest answer.`;
    case 'gone':
      return t`The conversation of this session is no longer on ${computer}.`;
    case 'worktree_removed':
      return t`The worktree of this session was removed, so there are no files to continue with.`;
    case 'older_program':
      return t`Update ${agent} on ${computer} for this.`;
    case 'unknown':
      return t`Nobody knows where this answer is in the conversation.`;
  }
}

export function filesWords({ question, worktree, directory }: AgentSession): string {
  if (question) return t`An empty folder of its own.`;
  return worktree
    ? t`A new worktree with the files as they are now, without what Git ignores, such as .env.`
    : t`The same folder, ${revealHidden(folderName(directory))}, with the files as they are now.`;
}
