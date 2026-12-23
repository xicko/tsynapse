import type { Node, Terminal } from '@tsynapse/api';

import { howToTrust } from '@/features/nodes/node-card';

export type Obstacle = { readonly title: string; readonly help: string };
export type Host = { readonly node: Node; readonly obstacle?: Obstacle };

const notConnected: Obstacle = {
  title: 'Not connected',
  help: 'Turn it on and check that tsyn node runs there.',
};

const notOffered: Obstacle = {
  title: 'Does not offer terminals',
  help: 'Add terminal to TSYN_NODE_CAPABILITIES there and start tsyn node again.',
};

function obstacleOf(node: Node): Obstacle | undefined {
  if (!node.connected) return notConnected;
  if (node.withheldCapabilities.some(({ capability }) => capability === 'terminal')) {
    return { title: 'Not trusted by the hub', help: howToTrust(node.id, 'terminal') };
  }
  return node.capabilities.includes('terminal') ? undefined : notOffered;
}

export function hostsOf(nodes: readonly Node[]): readonly Host[] {
  const hosts = nodes.map((node): Host => {
    const obstacle = obstacleOf(node);
    return obstacle ? { node, obstacle } : { node };
  });
  return [
    ...hosts.filter(({ obstacle }) => !obstacle),
    ...hosts.filter(({ obstacle }) => obstacle),
  ];
}

export function newestFirst(terminals: readonly Terminal[]): readonly Terminal[] {
  return [...terminals].reverse();
}
