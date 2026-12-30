import { t } from '@lingui/core/macro';
import type { Device, Node, Terminal } from '@tsynapse/api';

import { isAndroid, takesControl } from '@/features/devices/device-facts';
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
  help: t`Turn on "Shell" in the app there, or install again and add terminal to its --capabilities.`,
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

export const phonesToOpen = (devices: readonly Device[]) =>
  devices.filter((device) => isAndroid(device) && device.online && takesControl(device));

export function newestFirst<Any extends Terminal>(terminals: readonly Any[]): readonly Any[] {
  return [...terminals].reverse();
}
