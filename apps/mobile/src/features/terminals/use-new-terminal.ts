import type { Node } from '@tsynapse/api';

import { showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import { likelySize } from './terminal-store';
import { useOpenTerminal } from './terminals-queries';

type Computer = Pick<Node, 'id' | 'displayName'>;

export function useNewTerminal() {
  const { mutateAsync, isPending, variables } = useOpenTerminal();
  const size = likelySize(useContentSize());

  const openOn = async ({ id: nodeId, displayName }: Computer, directory?: string) => {
    try {
      const { id } = await mutateAsync({ nodeId, ...(directory ? { directory } : {}), ...size });
      openOnTab({ pathname: '/terminal', params: { id } });
    } catch (error) {
      showFailure(`Could not open a terminal on ${displayName}`, error);
    }
  };

  const openingOn = isPending && variables && 'nodeId' in variables ? variables.nodeId : undefined;
  return { openOn, openingOn };
}
