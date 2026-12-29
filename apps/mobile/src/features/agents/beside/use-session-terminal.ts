import { t } from '@lingui/core/macro';
import type { AgentSession, Terminal } from '@tsynapse/api';

import { useNodes } from '@/features/nodes/nodes-queries';
import { hostsOf, newestFirst } from '@/features/terminals/hosts';
import { likelySize } from '@/features/terminals/terminal-store';
import { useOpenTerminal, useTerminals } from '@/features/terminals/terminals-queries';
import { showFailure } from '@/hub/show-failure';
import { useContentSize } from '@/navigation/layout-store';
import { useItemsOf } from '@/queries/items-of';

import { openTerminalBeside } from '../open-agent';

type Workplace = Pick<AgentSession, 'id' | 'nodeId' | 'directory' | 'worktree'>;

export function terminalIn(
  { nodeId, directory }: Workplace,
  terminals: readonly Terminal[],
): Terminal | undefined {
  return newestFirst(terminals).find(
    (terminal) =>
      terminal.nodeId === nodeId &&
      terminal.directory === directory &&
      !terminal.ended &&
      !terminal.tmux &&
      !terminal.deviceId,
  );
}

export function useSessionTerminal(session: Workplace) {
  const { id: sessionId, nodeId, directory, worktree } = session;
  const nodes = useItemsOf(useNodes(), t`computers`);
  const terminals = useItemsOf(useTerminals(false), t`open terminals`);
  const { mutate, isPending } = useOpenTerminal();
  const size = likelySize(useContentSize());
  const host = hostsOf(nodes).find(({ node }) => node.id === nodeId);
  const computer = host?.node.displayName;
  const isOffered = host !== undefined && !host.obstacle && !worktree?.removed;

  const openNew = () =>
    mutate(
      { nodeId, directory, ...size },
      {
        onSuccess: ({ id }) => openTerminalBeside(sessionId, id),
        onError: (error) =>
          showFailure(
            computer ? t`Could not open a terminal on ${computer}` : t`Could not open a terminal`,
            error,
          ),
      },
    );

  const show = () => {
    const known = terminalIn(session, terminals);
    if (known) openTerminalBeside(sessionId, known.id);
    else openNew();
  };

  return { isOffered, isPending, show, openNew };
}
