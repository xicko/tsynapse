import { t } from '@lingui/core/macro';
import type { Node, WithheldCapability } from '@tsynapse/api';
import { Group, PlatformIcon, Section, Text } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { YStack } from 'tamagui';

import { PlainText } from '@/components/plain-text-view';

import type { Obstacle } from './capabilities';
import { AllowButton } from './trust';

type Capability = WithheldCapability['capability'];
type Computer = { readonly node: Node; readonly obstacle?: Obstacle };
type KindProps = { readonly capability: Capability; readonly notOffered: Obstacle };

function reasonOf(obstacle: Obstacle, notOffered: Obstacle): string {
  return obstacle === notOffered ? obstacle.title : `${obstacle.title}. ${obstacle.help}`;
}

type OneProps = KindProps & { readonly node: Node; readonly obstacle: Obstacle };

function NotReadyRow({ node, obstacle, capability, notOffered }: OneProps) {
  const isOffered =
    node.connected && node.withheldCapabilities.some((one) => one.capability === capability);
  const mayAllow = isOffered && node.trust?.mayAllow === true;
  return (
    <LinedRow>
      <PlatformIcon platform={node.os} />
      <YStack flex={1} minW={0} gap="$0.5">
        <Text fontSize="$3" fontWeight="500">
          {node.displayName}
        </Text>
        <PlainText fontSize="$2" color="$textMuted">
          {mayAllow ? t`It is ready and waits for your yes.` : reasonOf(obstacle, notOffered)}
        </PlainText>
      </YStack>
      {mayAllow ? <AllowButton node={node} capability={capability} /> : null}
    </LinedRow>
  );
}

type NotReadyProps = KindProps & {
  readonly label: string;
  readonly computers: readonly Computer[];
};

export function NotReady({ label, computers, ...kind }: NotReadyProps) {
  const { notOffered } = kind;
  const waiting = computers.flatMap(({ node, obstacle }) => (obstacle ? [{ node, obstacle }] : []));
  if (waiting.length === 0) return null;
  return (
    <Section label={label}>
      <Group>
        {waiting.map(({ node, obstacle }) => (
          <NotReadyRow key={node.id} node={node} obstacle={obstacle} {...kind} />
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
