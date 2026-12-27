import { t } from '@lingui/core/macro';
import type { Node, WithheldCapability } from '@tsynapse/api';
import type { RowIcon } from '@tsynapse/ui';

const capabilityNames: Readonly<Record<string, string>> = {
  battery: t`battery level`,
  wake: t`waking devices`,
  power: t`sleep and shutdown`,
  adb: t`phone control over adb`,
  terminal: t`shell`,
  agent: t`agents`,
  files: t`receiving files`,
  notifications: t`its notifications`,
  backup: t`copies of the backups`,
  folders: t`synced folders`,
};

const capabilityIcons: Readonly<Record<string, RowIcon>> = {
  battery: 'battery',
  wake: 'wake',
  power: 'power',
  adb: 'phone',
  terminal: 'shell',
  agent: 'agents',
  files: 'receive',
  notifications: 'notifications',
  backup: 'backup',
  folders: 'syncFolders',
};

export type TrustedCapability = NonNullable<Node['trust']>['given'][number]['capability'];
export type Lack = { readonly capability: string; readonly reason: string };
export type Obstacle = { readonly title: string; readonly help: string };

export const capabilityName = (capability: string) => capabilityNames[capability] ?? capability;
export const capabilityIcon = (capability: string) => capabilityIcons[capability] ?? 'tool';

export function sentence(text: string): string {
  const trimmed = text.trim();
  const capital = trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
  return /[.!?…]$/.test(capital) ? capital : `${capital}.`;
}

export function howToTrust(nodeId: string, capability: WithheldCapability['capability']): string {
  return t`Run ~/tsynapse/hub.sh trust ${capability}:${nodeId} on the computer of the hub.`;
}

function howToAllow(node: Node, capability: WithheldCapability['capability']): string {
  if (!node.trust) return howToTrust(node.id, capability);
  const itsPage = t`Devices > ${{ displayName: node.displayName }} > Settings`;
  if (node.trust.mayAllow) return t`Allow it under ${itsPage}.`;
  return t`Allow it on your phone under ${itsPage}. Or: ${{ howToTrust: howToTrust(node.id, capability) }}`;
}

export function lackOf(node: Node, capability: string): Lack | undefined {
  return node.unavailableCapabilities?.find((lack) => lack.capability === capability);
}

export function obstacleTo(
  node: Node,
  capability: WithheldCapability['capability'],
  notOffered: Obstacle,
): Obstacle | undefined {
  if (!node.connected) {
    return { title: t`Not connected`, help: t`Turn it on. tsynapse has to run there.` };
  }
  if (node.withheldCapabilities.some((withheld) => withheld.capability === capability)) {
    return { title: t`Not trusted by the hub`, help: howToAllow(node, capability) };
  }
  if (node.capabilities.includes(capability)) return undefined;
  const lack = lackOf(node, capability);
  return lack ? { title: t`Not available now`, help: sentence(lack.reason) } : notOffered;
}

type Offer = { readonly obstacle?: Obstacle; readonly sleeps?: boolean };

export function usefulFirst<Kind extends Offer>(
  offers: readonly Kind[],
  notOffered: Obstacle,
): readonly Kind[] {
  const placeOf = ({ obstacle, sleeps }: Kind) => {
    if (!obstacle || sleeps) return 0;
    return obstacle === notOffered ? 2 : 1;
  };
  return [...offers].sort((one, other) => placeOf(one) - placeOf(other));
}

export function isForAgents({ capabilities, withheldCapabilities }: Node): boolean {
  return (
    capabilities.includes('agent') ||
    withheldCapabilities.some(({ capability }) => capability === 'agent')
  );
}

export function offersOnceOn(
  { connected, capabilities, withheldCapabilities }: Node,
  capability: WithheldCapability['capability'],
): boolean {
  const isWithheld = withheldCapabilities.some((withheld) => withheld.capability === capability);
  return !connected && !isWithheld && capabilities.includes(capability);
}
