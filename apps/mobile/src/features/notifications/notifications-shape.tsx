import { Group } from '@tsynapse/ui';
import { Skeleton, SkeletonText } from '@tsynapse/ui/show/skeleton';
import { SkeletonHeading, SkeletonRow } from '@tsynapse/ui/show/skeleton-rows';
import { View, XStack, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';

import { appIconSize } from './app-icon';

const rows = [0, 1, 2, 3, 4, 5];

export function NotificationsShape() {
  return (
    <YStack gap="$2" pt="$2">
      <SkeletonHeading />
      <Group>
        {rows.map((row) => (
          <SkeletonRow key={row}>
            <Skeleton width={appIconSize} height={appIconSize} />
            <YStack flex={1} minW={0} gap="$0.5">
              <SkeletonText at={row} />
              <SkeletonText lines={2} at={row + 2} />
              <SkeletonText size="$2" at={row + 1} />
            </YStack>
          </SkeletonRow>
        ))}
      </Group>
    </YStack>
  );
}

export function NotificationsPageShape() {
  return (
    <PageColumn kind="list" gap="$2">
      <XStack gap="$2">
        <View flex={1}>
          <Skeleton width="100%" height="$true" rounded="$4" />
        </View>
        <Skeleton width="$true" height="$true" rounded="$4" />
      </XStack>
      <NotificationsShape />
    </PageColumn>
  );
}
