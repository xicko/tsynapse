import { Card, oneOff } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const programs = Array.from({ length: 16 }, (_, program) => program);

export function ProgramsShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$4">
      <XStack items="center" gap="$3" minH="$true">
        <Skeleton width="$5" height="$5" />
        <YStack flex={1} minW={0}>
          <SkeletonText size="$5" at={1} />
          <SkeletonText size="$2" />
        </YStack>
      </XStack>
      <YStack gap="$5">
        <YStack gap="$3">
          <XStack flexWrap="wrap" gap="$2">
            <SkeletonButton width="$12" />
            <SkeletonButton width={oneOff(264, 'as wide as the longer button')} />
          </XStack>
          <SkeletonButton width="100%" />
        </YStack>
        <YStack gap="$2">
          <SkeletonHeading />
          <Card py="$2" gap="$1">
            {programs.map((program) => (
              <XStack key={program} items="center" gap="$3" minH="$6">
                <View flex={1}>
                  <SkeletonText at={program} />
                </View>
                <Skeleton width="$6" />
              </XStack>
            ))}
          </Card>
        </YStack>
      </YStack>
    </PageColumn>
  );
}
