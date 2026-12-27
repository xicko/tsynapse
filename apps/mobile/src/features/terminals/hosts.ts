import { t } from '@lingui/core/macro';
import type { Node, Terminal } from '@tsynapse/api';

import {
  obstacleTo,
  offersOnceOn,
  usefulFirst,
  type Obstacle,
} from '@/features/nodes/capabilities';

export type Host = {
  readonly node: Node;
  readonly obstacle?: Obstacle;
  readonly sleeps?: boolean;
};

export const notOffered: Obstacle = {
  title: t`Does not offer terminals`,
  help: t`Turn on "Shell" in the app there. Without the app, run the install command again with terminal.`,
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
  return usefulFirst(hosts, notOffered);
}

export function newestFirst(terminals: readonly Terminal[]): readonly Terminal[] {
  return [...terminals].reverse();
}
