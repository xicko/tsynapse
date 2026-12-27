import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

export function ProgramsShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$4">
      <XStack items="center" gap="$3" minH="$true">
        <Skeleton width="$6" height="$6" />
        <YStack flex={1} minW={0}>
          <SkeletonText size="$5" />
          <SkeletonText size="$2" at={1} />
        </YStack>
      </XStack>
      <Skeleton width="$12" height="$8" rounded="$4" />
      <SkeletonGroup heading detail={false} />
      <SkeletonGroup heading detail={false} rows={3} />
    </PageColumn>
  );
}
