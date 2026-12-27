import { Card, oneOff } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const sections = [6, 4, 4, 3];

export function HubShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      {sections.map((facts, section) => (
        <YStack key={section} gap="$2">
          <SkeletonHeading />
          <Card py="$2" gap="$1">
            {Array.from({ length: facts }, (_, fact) => (
              <XStack key={fact} items="center" gap="$2" minH={oneOff(28, 'as high as one fact')}>
                <View flex={1}>
                  <SkeletonText size="$3" at={fact} />
                </View>
                <Skeleton width="$10" />
              </XStack>
            ))}
          </Card>
        </YStack>
      ))}
    </PageColumn>
  );
}
