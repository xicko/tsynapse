import { oneOff } from '@tsynapse/ui';
import { Skeleton } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const sections = [2, 3];
const high = oneOff(52, 'as high as one terminal');

export function TerminalsShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      {sections.map((rows, section) => (
        <YStack key={section} gap="$2">
          <SkeletonHeading />
          {Array.from({ length: rows }, (_, row) => (
            <XStack key={row} gap="$2">
              <View flex={1}>
                <Skeleton width="100%" height={high} rounded="$4" />
              </View>
              <Skeleton width={high} height={high} rounded="$4" />
            </XStack>
          ))}
        </YStack>
      ))}
    </PageColumn>
  );
}
