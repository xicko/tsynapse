import type { ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { Group } from '../components/group';
import { rowDetail, rowGap, rowIcon, rowShape, rowTitle } from '../components/row-shape';

import { LoadingShape, Skeleton, SkeletonText } from './skeleton';

const usualRows = 6;

type SkeletonGroupProps = {
  readonly rows?: number;
  readonly icon?: boolean | number;
  readonly detail?: boolean | number;
  readonly end?: number;
  readonly heading?: boolean;
};

export function SkeletonHeading() {
  return (
    <View px="$1">
      <SkeletonText size="$2" widest="28%" />
    </View>
  );
}

export function SkeletonRow({ children }: { readonly children: ReactNode }) {
  return <XStack {...rowShape}>{children}</XStack>;
}

export function SkeletonGroup({
  rows = usualRows,
  icon = false,
  detail = true,
  end,
  heading = false,
}: SkeletonGroupProps) {
  const size = icon === true ? rowIcon : icon;
  return (
    <YStack gap="$2">
      {heading ? <SkeletonHeading /> : null}
      <Group>
        {Array.from({ length: rows }, (_, row) => (
          <SkeletonRow key={row}>
            {size ? <Skeleton width={size} height={size} /> : null}
            <YStack flex={1} minW={0} gap={rowGap}>
              <SkeletonText size={rowTitle.fontSize} at={row} />
              {detail ? (
                <SkeletonText size={rowDetail.fontSize} lines={Number(detail)} at={row + 1} />
              ) : null}
            </YStack>
            {end ? <Skeleton width={end} /> : null}
          </SkeletonRow>
        ))}
      </Group>
    </YStack>
  );
}

type SkeletonRowsProps = SkeletonGroupProps & { readonly label: string };

export function SkeletonRows({ label, ...shape }: SkeletonRowsProps) {
  return (
    <LoadingShape label={label}>
      <SkeletonGroup {...shape} />
    </LoadingShape>
  );
}
