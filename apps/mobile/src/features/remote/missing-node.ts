import type { Node } from '@tsynapse/api';

import { lackOf, sentence } from '@/features/nodes/capabilities';

export const noComputer = 'No computer is connected. A phone is controlled through one of them.';
export const noAdbNode =
  'No connected computer may control phones. Allow it on the page of one, under Devices.';

type MissingNode = { readonly text: string; readonly node?: Node };

function explainMissingNode(connected: readonly Node[]): MissingNode {
  if (connected.length === 0) return { text: noComputer };
  for (const node of connected) {
    const withheld = node.withheldCapabilities.find(({ capability }) => capability === 'adb');
    if (withheld) {
      return { node, text: `The hub does not use ADB on ${node.displayName}: ${withheld.reason}.` };
    }
  }
  for (const node of connected) {
    const lack = lackOf(node, 'adb');
    if (lack) {
      const text = `ADB is not available on ${node.displayName}. ${sentence(lack.reason)}`;
      return { node, text };
    }
  }
  return { text: noAdbNode };
}

export function findMissingNode(nodes: readonly Node[] | undefined): MissingNode | undefined {
  const connected = nodes?.filter((node) => node.connected);
  if (!connected || connected.some(({ capabilities }) => capabilities.includes('adb'))) {
    return undefined;
  }
  return explainMissingNode(connected);
}
