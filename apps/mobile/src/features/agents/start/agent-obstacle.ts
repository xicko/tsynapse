import type { AgentProvider } from '@tsynapse/api';

import { isWithin } from './find-folders';

export function agentObstacle(
  agents: readonly Pick<AgentProvider, 'directories'>[],
  folder: string,
): string | undefined {
  if (agents.length === 0) return 'No agent runs on this computer';
  const isAllowed = agents.some(({ directories }) =>
    directories.some((root) => isWithin(root, folder)),
  );
  return isAllowed ? undefined : 'Agents may not work in this folder';
}
