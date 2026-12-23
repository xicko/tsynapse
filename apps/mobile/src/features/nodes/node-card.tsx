import type { Node, WithheldCapability } from '@tsynapse/api';
import { Card, PlatformIcon } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { timeAgo } from '@/time/format-time';

import { capabilityName, howToTrust, sentence, type Lack } from './capabilities';

function presence({ connected, disconnectedAt }: Node, now: number): string {
  if (connected) return 'Connected';
  if (!disconnectedAt) return 'Not connected';
  return `Last seen ${timeAgo(disconnectedAt, now)}`;
}

const uses: Readonly<Record<WithheldCapability['capability'], string>> = {
  adb: 'control phones',
  terminal: 'open a terminal',
  agent: 'run coding agents',
};

type WithheldProps = WithheldCapability & { readonly nodeId: string };

function Withheld({ nodeId, capability, reason }: WithheldProps) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" fontWeight="500" color="$warningText">
        {`Not allowed to ${uses[capability]} yet`}
      </Text>
      <Text fontSize="$2" color="$textMuted" select="text">
        {`${howToTrust(nodeId, capability)} The hub says: ${reason}.`}
      </Text>
    </YStack>
  );
}

function Unavailable({ capability, reason }: Lack) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" fontWeight="500" color="$warningText">
        {`Not available: ${capabilityName(capability)}`}
      </Text>
      <Text fontSize="$2" color="$textMuted" select="text">
        {sentence(reason)}
      </Text>
    </YStack>
  );
}

export function NodeCard({ node, now }: { readonly node: Node; readonly now: number }) {
  return (
    <Card>
      <XStack gap="$3" items="center">
        <PlatformIcon platform={node.os} />
        <YStack flex={1}>
          <Text fontWeight="600" numberOfLines={1}>
            {node.displayName}
          </Text>
          <Text fontSize="$2" color={node.connected ? '$successText' : '$textMuted'}>
            {presence(node, now)}
          </Text>
        </YStack>
        <Text fontSize="$2" color="$textMuted">
          {node.version}
        </Text>
      </XStack>
      <Text fontSize="$2" color="$textMuted">
        {node.capabilities.map(capabilityName).join(', ') || 'Nothing available here'}
      </Text>
      {node.withheldCapabilities.map((withheld) => (
        <Withheld key={withheld.capability} nodeId={node.id} {...withheld} />
      ))}
      {node.problem ? (
        <Text fontSize="$2" color="$dangerText">
          {node.problem}
        </Text>
      ) : null}
      {node.unavailableCapabilities?.map((lack) => (
        <Unavailable key={lack.capability} {...lack} />
      ))}
    </Card>
  );
}
