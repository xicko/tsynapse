import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading } from '@tsynapse/ui/show/skeleton-rows';
import { YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

import { SessionShape } from '../overview/session-shape';

const parts = [0, 1, 2];

export function MorningShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      <YStack gap="$1" px="$1">
        <SkeletonText size="$4" lines={2} />
        <SkeletonText size="$2" widest="40%" />
      </YStack>
      {parts.map((part) => (
        <YStack key={part} gap="$3">
          <SkeletonHeading />
          <SessionShape />
        </YStack>
      ))}
    </PageColumn>
  );
}
