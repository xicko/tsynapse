import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';

import { lackOf } from '@/features/nodes/capabilities';
import { sentence } from '@/sentences/sentence';

export const noComputer = t`A phone is controlled through a computer. None is connected.`;
export const noAdbNode = t`No connected computer offers to control phones. Turn it on in the settings of the app there.`;

type MissingNode = { readonly text: string; readonly node?: Node };

function explainMissingNode(connected: readonly Node[]): MissingNode {
  if (connected.length === 0) return { text: noComputer };
  for (const node of connected) {
    const withheld = node.withheldCapabilities.find(({ capability }) => capability === 'adb');
    if (withheld) {
      return {
        node,
        text: t`The hub does not use ADB on ${{ computer: node.displayName }}: ${{ reason: withheld.reason }}.`,
      };
    }
  }
  for (const node of connected) {
    const lack = lackOf(node, 'adb');
    if (lack) {
      const text = t`ADB is not available on ${{ computer: node.displayName }}. ${{ reason: sentence(lack.reason) }}`;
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
