import type { Node } from '@tsynapse/api';

import { lackOf, sentence } from '@/features/nodes/capabilities';

export const noAdbNode =
  'No connected computer can run ADB. Start tsyn node with the adb capability on one.';

function explainMissingNode(connected: readonly Node[]): string {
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
