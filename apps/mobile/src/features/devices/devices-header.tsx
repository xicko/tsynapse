import type { Device } from '@tsynapse/api';
import { RefreshCw } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { Text, XStack } from 'tamagui';

import { readingWidth } from '@/queries/feed-list';

type DevicesHeaderProps = {
  readonly devices: readonly Device[];
  readonly refreshing: boolean;
  readonly onRefresh: () => void;
};

export function DevicesHeader({ devices, refreshing, onRefresh }: DevicesHeaderProps) {
  const online = devices.filter((device) => device.online).length;
  return (
    <XStack
      items="center"
      justify="space-between"
      width="100%"
      maxW={readingWidth}
      minH={32}
      self="center"
      px="$4"
    >
      <Text role="status" px="$1" fontSize="$2" color="$textMuted">
        {`${online} online · ${devices.length - online} offline`}
      </Text>
      {Platform.OS === 'web' ? (
        <Button
          look="ghost"
          aria-label="Refresh"
          busy={refreshing}
          width={44}
          height={44}
          p={0}
          icon={RefreshCw}
          onPress={onRefresh}
        />
      ) : null}
    </XStack>
  );
}
