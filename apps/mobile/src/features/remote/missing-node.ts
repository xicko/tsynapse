import type { Node } from '@tsynapse/api';

import { lackOf, sentence } from '@/features/nodes/capabilities';

export const noComputer = 'No computer is connected. A phone is controlled through one of them.';
export const noAdbNode =
  'No connected computer may control phones. Allow it for one on the page Computers.';

function explainMissingNode(connected: readonly Node[]): string {
  if (connected.length === 0) return noComputer;
  for (const { displayName, withheldCapabilities } of connected) {
    const withheld = withheldCapabilities.find(({ capability }) => capability === 'adb');
    if (withheld) return `The hub does not use ADB on ${displayName}: ${withheld.reason}.`;
  }
  for (const node of connected) {
    const lack = lackOf(node, 'adb');
    if (lack) return `ADB is not available on ${node.displayName}. ${sentence(lack.reason)}`;
  }
  return noAdbNode;
}

export function findMissingNode(nodes: readonly Node[] | undefined): string | undefined {
  const connected = nodes?.filter((node) => node.connected);
  if (!connected || connected.some(({ capabilities }) => capabilities.includes('adb'))) {
    return undefined;
  }
  return explainMissingNode(connected);
}
