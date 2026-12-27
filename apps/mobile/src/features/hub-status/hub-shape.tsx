import { Card, oneOff } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

const sections = [5, 4, 4];

export function HubShape() {
  return (
    <YStack gap="$5">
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
    </YStack>
  );
}
