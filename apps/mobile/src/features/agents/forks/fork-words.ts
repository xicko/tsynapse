import type { AgentForkPoint, AgentSession } from '@tsynapse/api';

import { folderName, providerName } from '../names';
import { revealHidden } from '../text/plain-text';

type Obstacle = NonNullable<AgentForkPoint['obstacle']>;

export function obstacleWords(
  obstacle: Obstacle,
  { provider }: AgentSession,
  computer: string,
): string {
  const agent = providerName(provider);
  switch (obstacle) {
    case 'working':
      return `${agent} still works on this answer.`;
    case 'newest_only':
      return `${agent} can only go on from its newest answer.`;
    case 'gone':
      return `The conversation of this session is no longer on ${computer}.`;
    case 'worktree_removed':
      return 'The worktree of this session was removed, so there are no files to go on with.';
    case 'older_program':
      return `Update ${agent} on ${computer} for this.`;
    case 'unknown':
      return 'Nobody knows where this answer is in the conversation.';
  }
}

export function filesWords({ question, worktree, directory }: AgentSession): string {
  if (question) return 'An empty folder of its own.';
  return worktree
    ? 'A new worktree with the files as they are now, without what Git ignores, such as .env.'
    : `The same folder, ${revealHidden(folderName(directory))}, with the files as they are now.`;
}
