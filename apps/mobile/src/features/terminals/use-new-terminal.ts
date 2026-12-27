import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';

import { showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import { terminalInPage } from './shown-terminals';
import { likelySize } from './terminal-store';
import { useOpenTerminal } from './terminals-queries';

type Computer = Pick<Node, 'id' | 'displayName'>;
type Beginning = { readonly directory?: string | undefined; readonly typed?: string };

export function useNewTerminal() {
  const { mutateAsync, isPending, variables } = useOpenTerminal();
  const size = likelySize(useContentSize());

  const openOn = async (
    { id: nodeId, displayName }: Computer,
    { directory, typed }: Beginning = {},
  ) => {
    try {
      const { id } = await mutateAsync({
        nodeId,
        ...(directory ? { directory } : {}),
        ...(typed ? { typed } : {}),
        ...size,
      });
      const showHere = terminalInPage();
      if (showHere) showHere(id);
      else openOnTab({ pathname: '/terminal', params: { id } });
    } catch (error) {
      showFailure(t`Could not open a terminal on ${displayName}`, error);
    }
  };

  const openingOn = isPending && variables && 'nodeId' in variables ? variables.nodeId : undefined;
  return { openOn, openingOn };
}
