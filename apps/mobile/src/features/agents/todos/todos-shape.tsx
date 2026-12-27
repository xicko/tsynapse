import { Group } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonHeading, SkeletonRow } from '@tsynapse/ui/show/skeleton-rows';
import { XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

const cards = [0, 1, 2, 3];
const buttons = [0, 1, 2];

function TodoShape({ at }: { readonly at: number }) {
  return (
    <Group>
      <SkeletonRow>
        <Skeleton width="$4" />
        <YStack flex={1} minW={0} gap="$1">
          <SkeletonText at={at} />
          <SkeletonText size="$2" at={at + 1} />
        </YStack>
      </SkeletonRow>
      <XStack px="$4" pb="$3" gap="$2">
        {buttons.map((button) => (
          <SkeletonButton key={button} />
        ))}
      </XStack>
    </Group>
  );
}

export function TodosShape() {
  return (
    <PageColumn kind="text" pt="$4" gap="$3">
      <SkeletonHeading />
      {cards.map((card) => (
        <TodoShape key={card} at={card} />
      ))}
    </PageColumn>
  );
}
