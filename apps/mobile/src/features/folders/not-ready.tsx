import { t } from '@lingui/core/macro';
import type { Node } from '@tsynapse/api';
import { Group, PlatformIcon, Section, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
import type { Obstacle } from '@/features/nodes/capabilities';
import { AllowButton } from '@/features/nodes/trust';

import { notOffered, type Helper } from './folder-text';

const reasonOf = (obstacle: Obstacle) =>
  obstacle === notOffered ? obstacle.title : `${obstacle.title}. ${obstacle.help}`;

type ComputerProps = { readonly node: Node; readonly obstacle: Obstacle };

function Computer({ node, obstacle }: ComputerProps) {
  const isOffered =
    node.connected && node.withheldCapabilities.some(({ capability }) => capability === 'folders');
  const mayAllow = isOffered && node.trust?.mayAllow === true;
  return (
    <LinedRow>
      <PlatformIcon platform={node.os} />
      <YStack flex={1} minW={0} gap="$0.5">
        <Text fontSize="$3" fontWeight="500">
          {node.displayName}
        </Text>
        <PlainText fontSize="$2" color="$textMuted">
          {mayAllow ? t`It is ready and waits for your yes.` : reasonOf(obstacle)}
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
    <Section label={t`Computers that cannot hold one yet`}>
      <Group>
        {waiting.map(({ node, obstacle }) => (
          <Computer key={node.id} node={node} obstacle={obstacle} />
        ))}
      </Group>
      {waiting.some(({ obstacle }) => obstacle === notOffered) ? (
        <Text px="$1" fontSize="$2" color="$textMuted">
          {notOffered.help}
        </Text>
      ) : null}
    </Section>
  );
}
