import { Text, YStack } from 'tamagui';

import type { NodeReport, ProgramStatus } from '@/desktop/desktop-shell';
import { capabilityName, type Lack } from '@/features/nodes/capabilities';

import { useWithheld } from './use-withheld';

function offers(capabilities: readonly string[], missing: readonly Lack[]): string {
  const working = capabilities.filter((name) => missing.every((lack) => lack.capability !== name));
  return working.map(capabilityName).join(', ') || 'nothing';
}

function elsewhere({ holder, hub }: Extract<ProgramStatus, { state: 'elsewhere' }>): string {
  const node =
    holder === 'service'
      ? 'the node that the install command set up'
      : 'the node of another tsynapse app';
  return `This computer is connected by ${node}${hub ? `, to ${hub}` : ''}. This app takes over when that one stops.`;
}

function describe(status: ProgramStatus, missing: readonly Lack[]): string {
  switch (status.state) {
    case 'off':
      return 'This computer offers nothing to the hub.';
    case 'starting':
      return 'Connecting to the hub…';
    case 'linked':
      return `Connected. Offers ${offers(status.capabilities, missing)}.`;
    case 'unlinked':
      return `Not connected, trying again. ${status.reason}`;
    case 'elsewhere':
      return elsewhere(status);
    case 'stopped':
      return `Stopped, starts again in ${status.retrySeconds} s. ${status.reason}`;
  }
}

const hasProblem = ({ state }: ProgramStatus) => state === 'unlinked' || state === 'stopped';

function colorOf(status: ProgramStatus) {
  if (status.state === 'linked' || status.state === 'elsewhere') return '$successText';
  return hasProblem(status) ? '$dangerText' : '$textMuted';
}

type StatusProps = { readonly status: ProgramStatus; readonly missing?: readonly Lack[] };

function StatusText({ status, missing = [] }: StatusProps) {
  return (
    <Text fontSize="$2" color={colorOf(status)} aria-live="polite">
      {describe(status, missing)}
    </Text>
  );
}

export function NewsProblem({ status }: { readonly status: ProgramStatus }) {
  return hasProblem(status) ? <StatusText status={status} /> : null;
}

function Lacks({ label, lacks }: { readonly label: string; readonly lacks: readonly Lack[] }) {
  return lacks.map(({ capability, reason }) => (
    <Text key={capability} fontSize="$2" color="$textMuted" style={{ overflowWrap: 'anywhere' }}>
      {`${label}: ${capabilityName(capability)}. ${reason}`}
    </Text>
  ));
}

function WithheldText() {
  return <Lacks label="The hub does not use" lacks={useWithheld()} />;
}

export function NodeStatusText({ report }: { readonly report: NodeReport }) {
  return (
    <YStack gap="$1">
      <StatusText status={report.status} missing={report.missing} />
      {report.status.state === 'linked' ? <WithheldText /> : null}
      <Lacks label="Not available" lacks={report.missing} />
    </YStack>
  );
}
