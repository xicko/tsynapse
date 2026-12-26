import type { Node, Terminal } from '@tsynapse/api';

import { obstacleTo, offersOnceOn, type Obstacle } from '@/features/nodes/capabilities';

export type Host = {
  readonly node: Node;
  readonly obstacle?: Obstacle;
  readonly sleeps?: boolean;
};

const notOffered: Obstacle = {
  title: 'Does not offer terminals',
  help: 'Turn on "Shell on this computer" in the app there. Without the app, run the install command again with terminal.',
};

const never = () => false;

export function hostsOf(
  nodes: readonly Node[],
  mayWake: (nodeId: string) => boolean = never,
): readonly Host[] {
  const present = nodes.filter(({ leftTailnet }) => !leftTailnet);
  const hosts = present.map((node): Host => {
    const obstacle = obstacleTo(node, 'terminal', notOffered);
    if (!obstacle) return { node };
    const sleeps = offersOnceOn(node, 'terminal') && mayWake(node.id);
    return { node, obstacle, sleeps };
  });
  const isUseful = ({ obstacle, sleeps }: Host) => !obstacle || sleeps === true;
  return [...hosts.filter(isUseful), ...hosts.filter((host) => !isUseful(host))];
}

export function newestFirst(terminals: readonly Terminal[]): readonly Terminal[] {
  return [...terminals].reverse();
}
