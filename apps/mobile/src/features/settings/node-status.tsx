import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import type { NodeReport, ProgramStatus } from '@/desktop/desktop-shell';
import { capabilityName, type Lack } from '@/features/nodes/capabilities';

import { awayReason } from './away-reason';
import { useWithheld } from './use-withheld';

function offers(capabilities: readonly string[], missing: readonly Lack[]): string {
  const working = capabilities.filter((name) => missing.every((lack) => lack.capability !== name));
  if (working.length === 0) return t`Connected. Offers nothing.`;
  const names = working.map(capabilityName).join(', ');
  return t`Connected. Offers ${names}.`;
}

type Elsewhere = Extract<ProgramStatus, { state: 'elsewhere' }>;

function connectedBy({ holder, hub }: Elsewhere): string {
  if (holder === 'service') {
    return hub
      ? t`This computer is connected by tsynapse from the install command, to ${hub}.`
      : t`This computer is connected by tsynapse from the install command.`;
  }
  return hub
    ? t`This computer is connected by another tsynapse app, to ${hub}.`
    : t`This computer is connected by another tsynapse app.`;
}

function describe(status: ProgramStatus, missing: readonly Lack[]): string {
  switch (status.state) {
    case 'off':
      return t`This computer offers nothing to the hub.`;
    case 'starting':
      return t`Connecting to the hub…`;
    case 'linked':
      return offers(status.capabilities, missing);
    case 'unlinked':
      return [t`Not connected, trying again.`, awayReason(status.reason)].join(' ');
    case 'elsewhere':
      return [connectedBy(status), t`This app takes over when that one stops.`].join(' ');
    case 'stopped': {
      const { retrySeconds: seconds, reason } = status;
      return [t`Stopped, starts again in ${seconds} s.`, reason].join(' ');
    }
  }
}

export const hasProblem = ({ state }: ProgramStatus) => state === 'unlinked' || state === 'stopped';

function colorOf(status: ProgramStatus) {
  if (status.state === 'linked' || status.state === 'elsewhere') return '$successText';
  return hasProblem(status) ? '$dangerText' : '$textMuted';
}

type StatusProps = { readonly status: ProgramStatus; readonly missing?: readonly Lack[] };

export function StatusText({ status, missing = [] }: StatusProps) {
  return (
    <Text fontSize="$2" color={colorOf(status)} aria-live="polite">
      {describe(status, missing)}
    </Text>
  );
}

function Lacks({ label, lacks }: { readonly label: string; readonly lacks: readonly Lack[] }) {
  return lacks.map(({ capability, reason }) => (
    <Text key={capability} fontSize="$2" color="$textMuted" style={{ overflowWrap: 'anywhere' }}>
      {`${label}: ${capabilityName(capability)}. ${reason}`}
    </Text>
  ));
}

function WithheldText() {
  return <Lacks label={t`The hub does not use`} lacks={useWithheld()} />;
}

export function NodeStatusText({ report }: { readonly report: NodeReport }) {
  return (
    <YStack gap="$1">
      <StatusText status={report.status} missing={report.missing} />
      {report.status.state === 'linked' ? <WithheldText /> : null}
      <Lacks label={t`Not available`} lacks={report.missing} />
    </YStack>
  );
}
