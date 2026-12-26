import type { Node, WithheldCapability } from '@tsynapse/api';

const capabilityNames: Readonly<Record<string, string>> = {
  battery: 'battery level',
  wake: 'waking devices',
  power: 'sleep and shutdown',
  adb: 'phone control over adb',
  terminal: 'shell',
  agent: 'agents',
  files: 'receiving files',
  notifications: 'its notifications',
  backup: 'copies of the backups',
  folders: 'folders that stay equal',
};

export type TrustedCapability = NonNullable<Node['trust']>['given'][number]['capability'];
export type Lack = { readonly capability: string; readonly reason: string };
export type Obstacle = { readonly title: string; readonly help: string };

export const capabilityName = (capability: string) => capabilityNames[capability] ?? capability;

export function sentence(text: string): string {
  const trimmed = text.trim();
  const capital = trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
  return /[.!?…]$/.test(capital) ? capital : `${capital}.`;
}

export function howToTrust(nodeId: string, capability: WithheldCapability['capability']): string {
  return `Add ${capability}:${nodeId} to TSYN_TRUSTED_NODES on the hub and start the hub again.`;
}

const inTheApp = 'Settings > Computers';

function howToAllow(node: Node, capability: WithheldCapability['capability']): string {
  if (!node.trust) return howToTrust(node.id, capability);
  if (node.trust.mayAllow) return `Allow it under ${inTheApp}.`;
  return `Allow it on your phone under ${inTheApp}. ${howToTrust(node.id, capability)}`;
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
    return { title: 'Not connected', help: 'Turn it on and check that tsyn node runs there.' };
  }
  if (node.withheldCapabilities.some((withheld) => withheld.capability === capability)) {
    return { title: 'Not trusted by the hub', help: howToAllow(node, capability) };
  }
  if (node.capabilities.includes(capability)) return undefined;
  const lack = lackOf(node, capability);
  return lack ? { title: 'Not available now', help: sentence(lack.reason) } : notOffered;
}

export function offersOnceOn(
  { connected, capabilities, withheldCapabilities }: Node,
  capability: WithheldCapability['capability'],
): boolean {
  const isWithheld = withheldCapabilities.some((withheld) => withheld.capability === capability);
  return !connected && !isWithheld && capabilities.includes(capability);
}
