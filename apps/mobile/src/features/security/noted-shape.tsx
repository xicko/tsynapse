import { oneOff } from '@tsynapse/ui';
import { Skeleton } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const kinds = [0, 1, 2, 3];

export function NotedShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      {kinds.map((kind) => (
        <YStack key={kind} gap="$2">
          <SkeletonHeading />
          <Skeleton width={oneOff(240, 'as wide as the three choices')} height="$8" rounded="$4" />
        </YStack>
      ))}
    </PageColumn>
  );
}
