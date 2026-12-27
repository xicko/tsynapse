import type { Node } from '@tsynapse/api';
import { Card, oneLineOrTwo, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { PlainText } from '@/features/agents/text/plain-text-view';
import { ComputerMark } from '@/features/devices/computer-mark';

import type { Obstacle } from './capabilities';

type UnusableComputerProps = {
  readonly node: Node;
  readonly obstacle: Obstacle;
  readonly notOffered: Obstacle;
  readonly outlook: string | undefined;
};

export function UnusableComputer({ node, obstacle, notOffered, outlook }: UnusableComputerProps) {
  return (
    <Card p="$3">
      <XStack gap="$3" items="center">
        <ComputerMark id={node.id} os={node.os} />
        <YStack flex={1} minW={0}>
          <Text fontWeight="600" color="$textMuted" numberOfLines={oneLineOrTwo()}>
            {node.displayName}
          </Text>
          <Text fontSize="$2" fontWeight="500" color="$warningText">
            {obstacle.title}
          </Text>
        </YStack>
      </XStack>
      {obstacle === notOffered ? null : (
        <PlainText fontSize="$2" color="$textMuted">
          {outlook ? `${obstacle.help} ${outlook}.` : obstacle.help}
        </PlainText>
      )}
    </Card>
  );
}

type HowToOfferProps = {
  readonly offers: readonly { readonly obstacle?: Obstacle }[];
  readonly notOffered: Obstacle;
};

export function HowToOffer({ offers, notOffered }: HowToOfferProps) {
  if (offers.every(({ obstacle }) => obstacle !== notOffered)) return null;
  return (
    <Text px="$1" fontSize="$2" color="$textMuted">
      {notOffered.help}
    </Text>
  );
}
