import { SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonButton } from '@tsynapse/ui/show/skeleton-card';
import { XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';

const kinds = [0, 1, 2, 3];
const choices = ['$8', '$8', '$12'] as const;

export function NotedShape() {
  return (
    <PageColumn kind="text" pt={pageEdge} gap="$5">
      {kinds.map((kind) => (
        <YStack key={kind} gap="$2">
          <SkeletonText at={kind} />
          <XStack gap="$2">
            {choices.map((width, choice) => (
              <SkeletonButton key={choice} width={width} height="$8" />
            ))}
          </XStack>
        </YStack>
      ))}
    </PageColumn>
  );
}
