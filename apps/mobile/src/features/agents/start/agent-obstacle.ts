import { t } from '@lingui/core/macro';
import type { AgentProvider } from '@tsynapse/api';

import { isWithin } from './find-folders';

export function agentObstacle(
  agents: readonly Pick<AgentProvider, 'directories'>[],
  folder: string,
): string | undefined {
  if (agents.length === 0) return t`No agent runs on this computer`;
  const isAllowed = agents.some(({ directories }) =>
    directories.some((root) => isWithin(root, folder)),
  );
  return isAllowed ? undefined : t`Agents may not work in this folder`;
}
