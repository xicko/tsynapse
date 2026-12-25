import type { Device } from '@tsynapse/api';
import { RefreshCw } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { Text, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ownDevices } from './device-groups';
import { useOutdatedSince } from './devices-queries';
import { PresenceButton } from './presence-button';

type DevicesHeaderProps = {
  readonly devices: readonly Device[];
  readonly refreshing: boolean;
  readonly onRefresh: () => void;
};

export function DevicesHeader({ devices, refreshing, onRefresh }: DevicesHeaderProps) {
  const own = ownDevices(devices);
  const online = own.filter((device) => device.online).length;
  const outdatedSince = useOutdatedSince();
  const now = useNow();
  return (
    <PageColumn kind="list" flexDirection="row" items="center" justify="space-between" minH={44}>
      <YStack flex={1} role="status" px="$1">
        <Text fontSize="$2" color="$textMuted">
          {`${online} online · ${own.length - online} offline`}
        </Text>
        {outdatedSince ? (
          <Text fontSize="$2" color="$dangerText">
            {`Not updated since ${clockTime(outdatedSince, now)}. The hub does not hear from Tailscale.`}
          </Text>
        ) : null}
      </YStack>
      <PresenceButton devices={devices} />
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
    </PageColumn>
  );
}
