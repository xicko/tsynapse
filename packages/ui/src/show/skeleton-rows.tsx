import { XStack, YStack } from 'tamagui';

import { Group } from '../components/list';
import { rowDetail, rowGap, rowIcon, rowShape, rowTitle } from '../components/row-shape';

import { LoadingShape, Skeleton, SkeletonText } from './skeleton';

const usualRows = 6;

type SkeletonRowsProps = {
  readonly label: string;
  readonly rows?: number;
  readonly icon?: boolean | number;
  readonly detail?: boolean;
};

export function SkeletonRows({
  label,
  rows = usualRows,
  icon = false,
  detail = true,
}: SkeletonRowsProps) {
  const size = icon === true ? rowIcon : icon;
  return (
    <LoadingShape label={label}>
      <Group>
        {Array.from({ length: rows }, (_, row) => (
          <XStack key={row} {...rowShape}>
            {size ? <Skeleton width={size} height={size} /> : null}
            <YStack flex={1} minW={0} gap={rowGap}>
              <SkeletonText size={rowTitle.fontSize} at={row} />
              {detail ? <SkeletonText size={rowDetail.fontSize} at={row + 1} /> : null}
            </YStack>
          </XStack>
        ))}
      </Group>
    </LoadingShape>
  );
}
