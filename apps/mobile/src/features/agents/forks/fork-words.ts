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
      return `${agent} on ${computer} is too old for this. Update it there.`;
    case 'unknown':
      return 'Nobody knows where this answer is in the conversation.';
  }
}

export function filesWords({ question, worktree, directory }: AgentSession): string {
  if (question) return 'The new session gets an empty folder of its own.';
  return worktree
    ? 'The new session gets a worktree of its own, with the files as they are now. Files that Git ignores, such as .env, are not in it.'
    : `The new session works in the same folder, ${revealHidden(folderName(directory))}, with the files as they are now.`;
}
