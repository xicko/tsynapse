import { Card } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

const computers = [0, 1];
const bars = [0, 1, 2];

export function LoadShape() {
  return (
    <PageColumn kind="text" pt="$3" gap="$5">
      <YStack gap="$2">
        <Skeleton width="100%" height="$8" rounded="$4" />
        <SkeletonText size="$2" lines={3} />
      </YStack>
      {computers.map((computer) => (
        <YStack key={computer} gap="$2">
          <SkeletonHeading />
          <Card gap="$4">
            {bars.map((bar) => (
              <YStack key={bar} gap="$2">
                <SkeletonText size="$3" at={bar} />
                <Skeleton width="100%" height="$2.5" rounded="$round" />
                <SkeletonText size="$2" lines={2} at={bar} />
              </YStack>
            ))}
          </Card>
        </YStack>
      ))}
    </PageColumn>
  );
}
