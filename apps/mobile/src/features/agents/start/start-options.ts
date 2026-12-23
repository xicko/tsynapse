import type { AgentProvider, AgentProviderList, Node } from '@tsynapse/api';

import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';
import type { Answer } from '@/hub/unwrap';

export type StartOption = {
  readonly node: Node;
  readonly agents: readonly Answer<AgentProvider>[];
  readonly obstacle?: Obstacle;
};

const notOffered: Obstacle = {
  title: 'Does not offer agents',
  help:
    'Turn agents on in the desktop app there, or name agent and the folders for it ' +
    'when you run the install command again.',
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
  const obstacle = obstacleTo(node, 'agent', notOffered);
  if (obstacle) return obstacle;
  if (problem !== undefined) return { title: 'Did not answer', help: `It said: ${problem}.` };
  return agents.length === 0 ? notInstalled : undefined;
}

export function startOptions(
  nodes: readonly Node[],
  { items, problems }: Answer<AgentProviderList>,
): readonly StartOption[] {
  const present = nodes.filter(({ leftTailnet }) => !leftTailnet);
  const options = present.map((node) => {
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
