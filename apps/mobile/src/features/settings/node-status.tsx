import { Text, YStack } from 'tamagui';

import type { NodeReport, ProgramStatus } from '@/desktop/desktop-shell';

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

function describe(status: ProgramStatus): string {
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

const hasProblem = ({ state }: ProgramStatus) => state === 'unlinked' || state === 'stopped';

function colorOf(status: ProgramStatus) {
  if (status.state === 'linked') return '$green10';
  return hasProblem(status) ? '$red10' : '$color10';
}

function StatusText({ status }: { readonly status: ProgramStatus }) {
  return (
    <Text fontSize="$2" color={colorOf(status)} aria-live="polite">
      {describe(status)}
    </Text>
  );
}

export function NewsProblem({ status }: { readonly status: ProgramStatus }) {
  return hasProblem(status) ? <StatusText status={status} /> : null;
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
      <StatusText status={report.status} />
      {report.status.state === 'linked' ? <WithheldText /> : null}
      <Lacks label="Not available" lacks={report.missing} />
    </YStack>
  );
}
