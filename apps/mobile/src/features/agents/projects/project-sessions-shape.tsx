import { Group } from '@tsynapse/ui';
import { LoadingShape, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonRow } from '@tsynapse/ui/show/skeleton-rows';
import { YStack } from 'tamagui';

type ProjectSessionsShapeProps = { readonly label: string; readonly rows: number };

export function ProjectSessionsShape({ label, rows }: ProjectSessionsShapeProps) {
  return (
    <LoadingShape label={label}>
      <Group>
        {Array.from({ length: rows }, (_, row) => (
          <SkeletonRow key={row}>
            <YStack flex={1} minW={0} gap="$1">
              <SkeletonText at={row} />
              <SkeletonText size="$2" at={row + 1} />
            </YStack>
          </SkeletonRow>
        ))}
      </Group>
    </LoadingShape>
  );
}
