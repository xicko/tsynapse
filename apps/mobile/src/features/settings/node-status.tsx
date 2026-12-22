import { Text, YStack } from 'tamagui';

import type { NodeReport, NodeStatus } from '@/desktop/desktop-shell';

const capabilityNames: Readonly<Record<string, string>> = {
  battery: 'battery level',
  wake: 'waking devices',
  adb: 'phone control over adb',
  terminal: 'shell',
  agent: 'agents',
};

const trustedOnly: readonly string[] = ['adb', 'terminal', 'agent'];

const nameOf = (capability: string) => capabilityNames[capability] ?? capability;

function describe(status: NodeStatus): string {
  switch (status.state) {
    case 'off':
      return 'This computer offers nothing to the hub.';
    case 'starting':
      return 'Connecting to the hub…';
    case 'linked':
      return `Connected. Offers ${status.capabilities.map(nameOf).join(', ') || 'nothing'}.`;
    case 'unlinked':
      return `Not connected, trying again. ${status.reason}`;
    case 'stopped':
      return `Stopped, starts again in ${status.retrySeconds} s. ${status.reason}`;
  }
}

function trustNeeded(status: NodeStatus): string | null {
  if (status.state !== 'linked') return null;
  const offered = status.capabilities.filter((capability) => trustedOnly.includes(capability));
  if (offered.length === 0) return null;
  const names = offered.map(nameOf).join(', ');
  return `Needs the trust of the hub: ${names}. Its setting TSYN_TRUSTED_NODES must list this computer for ${offered.join(', ')}.`;
}

function colorOf({ state }: NodeStatus) {
  if (state === 'linked') return '$green10';
  return state === 'unlinked' || state === 'stopped' ? '$red10' : '$color10';
}

export function NodeStatusText({ report }: { readonly report: NodeReport }) {
  const trust = trustNeeded(report.status);
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color={colorOf(report.status)} aria-live="polite">
        {describe(report.status)}
      </Text>
      {trust ? (
        <Text fontSize="$2" color="$color10">
          {trust}
        </Text>
      ) : null}
      {report.missing.map(({ capability, reason }) => (
        <Text key={capability} fontSize="$2" color="$color10">
          {`Not available: ${nameOf(capability)}. ${reason}`}
        </Text>
      ))}
    </YStack>
  );
}
