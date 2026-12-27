import type { Node } from '@tsynapse/api';

import { nodeListOptions } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { openOnTab } from '@/navigation/places';

import { hostsOf } from './hosts';
import { lastComputer } from './last-computer';
import { useNewTerminal } from './use-new-terminal';

function usualOf(nodes: readonly Node[]): Node | undefined {
  const ready = hostsOf(nodes).flatMap(({ node, obstacle }) => (obstacle ? [] : [node]));
  const last = lastComputer();
  if (last !== undefined) return ready.find(({ id }) => id === last);
  return ready.length === 1 ? ready[0] : undefined;
}

export function useNextTerminal(): () => Promise<void> {
  const { api, queryClient } = useHub();
  const { openOn } = useNewTerminal();
  return async () => {
    const nodes = await queryClient.query(nodeListOptions(api)).catch(() => undefined);
    const computer = usualOf(nodes?.items ?? []);
    if (computer) await openOn(computer);
    else openOnTab({ pathname: '/terminal', params: { id: undefined, view: undefined } });
  };
}
