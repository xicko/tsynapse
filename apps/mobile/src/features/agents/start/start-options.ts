import type { AgentProvider, AgentProviderList, Node } from '@tsynapse/api';

import { howToTrust } from '@/features/nodes/node-card';
import type { Answer } from '@/hub/unwrap';

export type Obstacle = { readonly title: string; readonly help: string };

export type StartOption = {
  readonly node: Node;
  readonly agents: readonly Answer<AgentProvider>[];
  readonly obstacle?: Obstacle;
};

const notConnected: Obstacle = {
  title: 'Not connected',
  help: 'Turn it on and check that tsyn node runs there.',
};

const notOffered: Obstacle = {
  title: 'Does not offer agents',
  help:
    'Install Claude Code or Codex there, add agent to TSYN_NODE_CAPABILITIES, ' +
    'name the folders in TSYN_AGENT_ROOTS and start tsyn node again.',
};

const notInstalled: Obstacle = {
  title: 'No agent installed',
  help: 'Install Claude Code or Codex there and log in once.',
};

function obstacleOf(
  node: Node,
  agents: readonly unknown[],
  problem: string | undefined,
): Obstacle | undefined {
  if (!node.connected) return notConnected;
  if (node.withheldCapabilities.some(({ capability }) => capability === 'agent')) {
    return { title: 'Not trusted by the hub', help: howToTrust(node.id, 'agent') };
  }
  if (!node.capabilities.includes('agent')) return notOffered;
  if (problem !== undefined) return { title: 'Did not answer', help: `It said: ${problem}.` };
  return agents.length === 0 ? notInstalled : undefined;
}

export function startOptions(
  nodes: readonly Node[],
  { items, problems }: Answer<AgentProviderList>,
): readonly StartOption[] {
  const options = nodes.map((node) => {
    const agents = items.filter(({ nodeId }) => nodeId === node.id);
    const problem = problems.find(({ nodeId }) => nodeId === node.id)?.message;
    const obstacle = obstacleOf(node, agents, problem);
    return obstacle ? { node, agents: [], obstacle } : { node, agents };
  });
  return [
    ...options.filter(({ obstacle }) => !obstacle),
    ...options.filter(({ obstacle }) => obstacle),
  ];
}
