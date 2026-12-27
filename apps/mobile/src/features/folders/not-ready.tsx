import type { Node } from '@tsynapse/api';
import { Group, PlatformIcon, Section } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { Text, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
import type { Obstacle } from '@/features/nodes/capabilities';
import { AllowButton } from '@/features/nodes/trust';

import type { Helper } from './folder-text';

type ComputerProps = { readonly node: Node; readonly obstacle: Obstacle };

function Computer({ node, obstacle }: ComputerProps) {
  const isOffered =
    node.connected && node.withheldCapabilities.some(({ capability }) => capability === 'folders');
  const mayAllow = isOffered && node.trust?.mayAllow === true;
  return (
    <XStack
      gap="$3"
      items="center"
      px="$4"
      py="$3"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <PlatformIcon platform={node.os} />
      <YStack flex={1} minW={0} gap="$0.5">
        <Text fontSize="$3" fontWeight="500">
          {node.displayName}
        </Text>
        <PlainText fontSize="$2" color="$textMuted">
          {mayAllow ? 'It is ready and waits for your yes.' : `${obstacle.title}. ${obstacle.help}`}
        </PlainText>
      </YStack>
      {mayAllow ? <AllowButton node={node} capability="folders" /> : null}
    </LinedRow>
  );
}

export function NotReady({ helpers }: { readonly helpers: readonly Helper[] }) {
  const waiting = helpers.flatMap(({ node, obstacle }) => (obstacle ? [{ node, obstacle }] : []));
  if (waiting.length === 0) return null;
  return (
    <Section label="Computers that cannot hold one yet">
      <Group>
        {waiting.map(({ node, obstacle }) => (
          <Computer key={node.id} node={node} obstacle={obstacle} />
        ))}
      </Group>
    </Section>
  );
}
