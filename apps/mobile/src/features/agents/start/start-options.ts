import type { AgentProvider, AgentProviderList, Node } from '@tsynapse/api';

import { obstacleTo, offersOnceOn, type Obstacle } from '@/features/nodes/capabilities';
import type { Answer } from '@/hub/unwrap';

export type StartOption = {
  readonly node: Node;
  readonly agents: readonly Answer<AgentProvider>[];
  readonly obstacle?: Obstacle;
  readonly sleeps?: boolean;
};

const notOffered: Obstacle = {
  title: 'Does not offer agents',
  help:
    'Turn on "Agents on this computer" in the app there. ' +
    'Without the app, run the install command again with agent and the folders for it.',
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

const never = () => false;

export function startOptions(
  nodes: readonly Node[],
  { items, problems }: Answer<AgentProviderList>,
  mayWake: (nodeId: string) => boolean = never,
): readonly StartOption[] {
  const present = nodes.filter(({ leftTailnet }) => !leftTailnet);
  const options = present.map((node): StartOption => {
    const agents = items.filter(({ nodeId }) => nodeId === node.id);
    const problem = problems.find(({ nodeId }) => nodeId === node.id)?.message;
    const obstacle = obstacleOf(node, agents, problem);
    if (!obstacle) return { node, agents };
    return { node, agents: [], obstacle, sleeps: offersOnceOn(node, 'agent') && mayWake(node.id) };
  });
  const isUseful = ({ obstacle, sleeps }: StartOption) => !obstacle || sleeps === true;
  return [...options.filter(isUseful), ...options.filter((option) => !isUseful(option))];
}
