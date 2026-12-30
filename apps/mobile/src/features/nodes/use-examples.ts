import { t } from '@lingui/core/macro';

import { useProviders } from '@/features/agents/use-providers';
import { useTellMissing } from '@/queries/missing-parts';

import { moreThanUsual, type Offered, offeredBy } from './add-computer';
import { useNodes } from './nodes-queries';

export type Example = {
  readonly id: string;
  readonly name: string;
  readonly offered: Offered;
  readonly leavesOutAgents: boolean;
};

export function useExamples(): readonly Example[] {
  const nodesQuery = useNodes();
  useTellMissing(nodesQuery, t`the other computers`);
  const { data: nodes = [] } = nodesQuery;
  const { data: providers } = useProviders();
  return nodes
    .filter(({ leftTailnet }) => !leftTailnet)
    .map(({ id, displayName, capabilities }) => {
      const folders = (providers?.items ?? [])
        .filter(({ nodeId }) => nodeId === id)
        .flatMap(({ directories }) => directories);
      const offered = offeredBy(capabilities, folders);
      const leavesOutAgents =
        capabilities.includes('agent') && !offered.capabilities.includes('agent');
      return { id, name: displayName, offered, leavesOutAgents };
    })
    .filter(({ offered }) => moreThanUsual(offered).length > 0);
}
