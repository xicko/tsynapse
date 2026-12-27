import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentProviderList, Node } from '@tsynapse/api';

import {
  obstacleTo,
  offersOnceOn,
  usefulFirst,
  type Obstacle,
} from '@/features/nodes/capabilities';
import type { Answer } from '@/hub/unwrap';

export type StartOption = {
  readonly node: Node;
  readonly agents: readonly Answer<AgentProvider>[];
  readonly obstacle?: Obstacle;
  readonly sleeps?: boolean;
};

export const notOffered: Obstacle = {
  title: t`Does not offer agents`,
  help: t`Turn on "Agents" in the app there, or install again and add agent to its --capabilities and folders to --agent-roots.`,
};

const notInstalled: Obstacle = {
  title: t`No agent installed`,
  help: t`Install Claude Code or Codex there and log in once.`,
};

function obstacleOf(
  node: Node,
  agents: readonly unknown[],
  problem: string | undefined,
): Obstacle | undefined {
  const obstacle = obstacleTo(node, 'agent', notOffered);
  if (obstacle) return obstacle;
  if (problem !== undefined) return { title: t`Did not answer`, help: t`It said: ${problem}.` };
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
  return usefulFirst(options, notOffered);
}
