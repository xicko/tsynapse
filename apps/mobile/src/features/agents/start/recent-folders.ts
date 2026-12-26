import type { AgentSession } from '@tsynapse/api';

const shown = 5;

export function recentFolders(
  sessions: readonly AgentSession[],
  nodeId: string,
): readonly string[] {
  const folders = sessions
    .filter(
      (session) => session.nodeId === nodeId && session.state !== 'failed' && !session.question,
    )
    .map(({ directory }) => directory);
  return [...new Set(folders)].slice(0, shown);
}
