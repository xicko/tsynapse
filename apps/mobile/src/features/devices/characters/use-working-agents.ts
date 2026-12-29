import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { useHubMissing } from '@/events/connection-watch';
import { useAgentsAtWork } from '@/features/agents/overview/overview-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useItemsOf } from '@/queries/items-of';

export function useWorkingAgents({ id, online }: Pick<Device, 'id' | 'online'>): number {
  const isHubMissing = useHubMissing();
  const nodes = useItemsOf(useNodes(), t`computers`);
  const atWork = useAgentsAtWork(id);
  const isLinked = nodes.some((node) => node.id === id && node.connected);
  return online && isLinked && !isHubMissing ? atWork : 0;
}
