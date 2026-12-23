import type { Node, Terminal } from '@tsynapse/api';

import { obstacleTo, type Obstacle } from '@/features/nodes/capabilities';

export type Host = { readonly node: Node; readonly obstacle?: Obstacle };

const notOffered: Obstacle = {
  title: 'Does not offer terminals',
  help: 'Turn the shell on in the desktop app there, or name terminal when you run the install command again.',
};

export function hostsOf(nodes: readonly Node[]): readonly Host[] {
  const present = nodes.filter(({ leftTailnet }) => !leftTailnet);
  const hosts = present.map((node): Host => {
    const obstacle = obstacleTo(node, 'terminal', notOffered);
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
