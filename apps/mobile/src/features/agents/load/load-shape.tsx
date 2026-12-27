import { Card } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { useContentSize } from '@/navigation/layout-store';

const computers = [0, 1];
const bars = [0, 1];
const shares = [0, 1, 2];
const roomForTheHint = 600;

function BarShape() {
  return (
    <YStack gap="$2">
      <SkeletonText at={1} />
      <Skeleton width="100%" height="$2.5" rounded="$round" />
      <XStack gap="$3">
        {shares.map((share) => (
          <View key={share} flex={1}>
            <SkeletonText size="$2" />
            <Skeleton width="$7" height="$5" />
          </View>
        ))}
      </XStack>
    </YStack>
  );
}

function LimitShape() {
  return (
    <YStack gap="$2">
      <SkeletonText size="$5" at={1} />
      <XStack items="center" gap="$2">
        <SkeletonButton width="$true" />
        <View flex={1}>
          <Skeleton width="100%" height="$1.5" rounded="$round" />
        </View>
        <SkeletonButton width="$true" />
      </XStack>
      <SkeletonText size="$2" lines={2} />
    </YStack>
  );
}

export function LoadShape() {
  const { width } = useContentSize();
  return (
    <PageColumn kind="text" pt="$3" gap="$5">
      <YStack gap="$2">
        <SkeletonButton width="100%" />
        <SkeletonText size="$2" lines={width < roomForTheHint ? 4 : 2} />
      </YStack>
      {computers.map((computer) => (
        <YStack key={computer} gap="$2">
          <SkeletonHeading />
          <Card gap="$4">
            {bars.map((bar) => (
              <BarShape key={bar} />
            ))}
            <LimitShape />
          </Card>
        </YStack>
      ))}
    </PageColumn>
  );
}
