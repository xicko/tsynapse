import { Card, oneOff } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

const accounts = [0, 1, 2];
const limits = [0, 1];

function LimitShape() {
  return (
    <YStack gap="$1.5">
      <SkeletonText size="$3" />
      <Skeleton height="$1.5" width="100%" rounded="$round" />
      <SkeletonText size="$2" at={2} />
    </YStack>
  );
}

export function AccountsShape() {
  return (
    <PageColumn kind="text" pt="$2" gap="$3">
      <XStack items="center" justify="space-between" gap="$3" pl="$1">
        <View flex={1}>
          <SkeletonText size="$2" />
        </View>
        <SkeletonButton width="$12" />
      </XStack>
      {accounts.map((account) => (
        <Card key={account} gap="$3">
          <YStack gap="$1">
            <SkeletonText size="$4" />
            <SkeletonText size="$2" at={1} />
          </YStack>
          <XStack flexWrap="wrap" columnGap="$5" rowGap="$3">
            {limits.map((limit) => (
              <View
                key={limit}
                flexBasis={oneOff(220, 'as wide as one limit')}
                grow={1}
                shrink={1}
                minW={0}
              >
                <LimitShape />
              </View>
            ))}
          </XStack>
          <SkeletonText size="$2" at={1} />
        </Card>
      ))}
    </PageColumn>
  );
}
