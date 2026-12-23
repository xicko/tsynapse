import type { Node } from '@tsynapse/api';
import { Card, PlatformIcon, SmoothHeight } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { takesDropsFor } from '@/features/files/drop-anywhere/takes-drops';
import { timeAgo } from '@/time/format-time';

import { capabilityName, sentence, type Lack } from './capabilities';
import { isRemovable, RemoveComputer } from './remove-computer';
import { Allowed, Withheld } from './trust';
import { NodeUpdates } from './updates';

function presence(node: Node, now: number): string {
  const { connected, disconnectedAt, leftTailnet } = node;
  if (connected) return 'Connected';
  const seen = disconnectedAt ? `Last seen ${timeAgo(disconnectedAt, now)}` : 'Not connected';
  return leftTailnet ? `${seen}, no longer on the tailnet` : seen;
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
    <Card p={0} {...takesDropsFor(node.id)}>
      <SmoothHeight>
        <YStack p="$4" gap="$2">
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
            <Withheld key={withheld.capability} node={node} withheld={withheld} />
          ))}
          {node.trust?.given.map((given) => (
            <Allowed key={given.capability} node={node} given={given} now={now} />
          ))}
          {node.problem ? (
            <Text fontSize="$2" color="$dangerText">
              {node.problem}
            </Text>
          ) : null}
          {node.unavailableCapabilities?.map((lack) => (
            <Unavailable key={lack.capability} {...lack} />
          ))}
          <NodeUpdates node={node} />
          {isRemovable(node, now) ? <RemoveComputer node={node} /> : null}
        </YStack>
      </SmoothHeight>
    </Card>
  );
}
