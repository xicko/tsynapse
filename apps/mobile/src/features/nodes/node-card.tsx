import type { Node } from '@tsynapse/api';
import { Card, PlatformIcon } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

function presence({ connected, disconnectedAt }: Node): string {
  if (connected) return 'Connected';
  if (!disconnectedAt) return 'Not connected';
  return `Last seen ${new Date(disconnectedAt).toLocaleString()}`;
}

export function NodeCard({ node }: { readonly node: Node }) {
  return (
    <Card>
      <XStack gap="$3" items="center">
        <PlatformIcon platform={node.os} />
        <YStack flex={1}>
          <Text fontWeight="600" numberOfLines={1}>
            {node.name}
          </Text>
          <Text fontSize="$2" color={node.connected ? '$green9' : '$color9'}>
            {presence(node)}
          </Text>
        </YStack>
        <Text fontSize="$2" color="$color9">
          {node.version}
        </Text>
      </XStack>
      <Text fontSize="$2" color="$color10">
        {node.capabilities.length > 0 ? node.capabilities.join(', ') : 'Nothing available here'}
      </Text>
    </Card>
  );
}
