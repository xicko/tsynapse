import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';

import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { obstacleTo, offersOnceOn, type Obstacle } from '@/features/nodes/capabilities';
import { useNodes } from '@/features/nodes/nodes-queries';
import type { Host } from '@/features/terminals/hosts';
import { useItemsOf } from '@/queries/items-of';

const notOffered: Obstacle = { title: t`Does not offer agents`, help: '' };

function computersWithAgents(
  nodes: readonly Node[],
  mayWake: (nodeId: string) => boolean,
): readonly Host[] {
  return nodes.flatMap((node): readonly Host[] => {
    if (node.leftTailnet) return [];
    const obstacle = obstacleTo(node, 'agent', notOffered);
    if (!obstacle) return [{ node }];
    return offersOnceOn(node, 'agent') ? [{ node, obstacle, sleeps: mayWake(node.id) }] : [];
  });
}

export function useComputersWithAgents(): readonly Host[] {
  const nodes = useItemsOf(useNodes(), t`computers`);
  return computersWithAgents(nodes, useSleepers().mayWake);
}
