import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton, SkeletonCard } from '@tsynapse/ui/show/skeleton-card';
import { XStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const several = [0, 1];

export function InstructionsShape() {
  return (
    <PageColumn kind="text" gap="$4">
      <SkeletonText size="$2" at={1} />
      {several.map((file) => (
        <SkeletonCard key={file} lines={['$4', '$2', '$4', '$4']} />
      ))}
    </PageColumn>
  );
}

export function InstructionsPageShape() {
  return (
    <>
      <PageColumn kind="text" pt={pageEdge} pb="$3">
        <XStack gap="$2">
          {several.map((computer) => (
            <SkeletonButton key={computer} height="$8" />
          ))}
        </XStack>
      </PageColumn>
      <InstructionsShape />
    </>
  );
}
