import { Button } from '@tsynapse/ui';
import type { Device } from '@tsynapse/api';
import { RefreshCw } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { Text, XStack } from 'tamagui';

import { deviceFilters, type DeviceFilter } from './device-order';

const filterLabels: Record<DeviceFilter, string> = {
  all: 'All',
  online: 'Online',
  offline: 'Offline',
};

type DevicesHeaderProps = {
  readonly devices: readonly Device[];
  readonly shown: number;
  readonly filter: DeviceFilter;
  readonly onFilter: (filter: DeviceFilter) => void;
  readonly refreshing: boolean;
  readonly onRefresh: () => void;
};

export function DevicesHeader({
  devices,
  shown,
  filter,
  onFilter,
  refreshing,
  onRefresh,
}: DevicesHeaderProps) {
  const online = devices.filter((device) => device.online).length;
  return (
    <XStack
      items="center"
      justify="space-between"
      flexWrap="wrap"
      gap="$2"
      px="$4"
      pt="$2"
      bg="$background"
    >
      <Text role="status" fontSize="$2" color="$textMuted">
        {`${online} online · ${shown} shown`}
      </Text>
      <XStack gap="$2" flexWrap="wrap">
        {Platform.OS === 'web' ? (
          <Button
            aria-label="Refresh"
            busy={refreshing}
            width={44}
            height={44}
            p={0}
            icon={RefreshCw}
            onPress={onRefresh}
          />
        ) : null}
        <XStack role="radiogroup" aria-label="Show devices" gap="$2">
          {deviceFilters.map((value) => (
            <Button
              key={value}
              role="radio"
              aria-checked={filter === value}
              height={44}
              px="$3"
              fontSize="$2"
              look={filter === value ? 'selected' : 'secondary'}
              onPress={() => onFilter(value)}
            >
              {filterLabels[value]}
            </Button>
          ))}
        </XStack>
      </XStack>
    </XStack>
  );
}
