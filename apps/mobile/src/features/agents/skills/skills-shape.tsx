import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const computers = [0, 1];

export function SkillsShape() {
  return (
    <PageColumn kind="text" gap="$4">
      <SkeletonButton width="100%" />
      <YStack gap="$1">
        <SkeletonText />
        <SkeletonText size="$2" at={2} />
        <SkeletonText size="$2" at={1} />
      </YStack>
      <SkeletonGroup detail={3} end={48} />
    </PageColumn>
  );
}

export function SkillsPageShape() {
  return (
    <>
      <PageColumn kind="text" pt={pageEdge} pb="$3">
        <XStack gap="$2">
          {computers.map((computer) => (
            <SkeletonButton key={computer} height="$8" />
          ))}
        </XStack>
      </PageColumn>
      <SkillsShape />
    </>
  );
}
