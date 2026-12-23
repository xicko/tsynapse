import { Text, YStack } from 'tamagui';

import type { NodeReport, NodeStatus } from '@/desktop/desktop-shell';

import { useWithheld } from './use-withheld';

const capabilityNames: Readonly<Record<string, string>> = {
  battery: 'battery level',
  wake: 'waking devices',
  adb: 'phone control over adb',
  terminal: 'shell',
  agent: 'agents',
  notifications: 'its notifications',
};

type Lack = NodeReport['missing'][number];

const nameOf = (capability: string) => capabilityNames[capability] ?? capability;

function offers(capabilities: readonly string[], missing: readonly Lack[]): string {
  const working = capabilities.filter((name) => missing.every((lack) => lack.capability !== name));
  return working.map(nameOf).join(', ') || 'nothing';
}

function describe({ status, missing }: NodeReport): string {
  switch (status.state) {
    case 'off':
      return 'This computer offers nothing to the hub.';
    case 'starting':
      return 'Connecting to the hub…';
    case 'linked':
      return `Connected. Offers ${offers(status.capabilities, missing)}.`;
    case 'unlinked':
      return `Not connected, trying again. ${status.reason}`;
    case 'stopped':
      return `Stopped, starts again in ${status.retrySeconds} s. ${status.reason}`;
  }
}

function colorOf({ state }: NodeStatus) {
  if (state === 'linked') return '$green10';
  return state === 'unlinked' || state === 'stopped' ? '$red10' : '$color10';
}

function Lacks({ label, lacks }: { readonly label: string; readonly lacks: readonly Lack[] }) {
  return lacks.map(({ capability, reason }) => (
    <Text key={capability} fontSize="$2" color="$color10" style={{ overflowWrap: 'anywhere' }}>
      {`${label}: ${nameOf(capability)}. ${reason}`}
    </Text>
  ));
}

function WithheldText() {
  return <Lacks label="The hub does not use" lacks={useWithheld()} />;
}

export function NodeStatusText({ report }: { readonly report: NodeReport }) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color={colorOf(report.status)} aria-live="polite">
        {describe(report)}
      </Text>
      {report.status.state === 'linked' ? <WithheldText /> : null}
      <Lacks label="Not available" lacks={report.missing} />
    </YStack>
  );
}
