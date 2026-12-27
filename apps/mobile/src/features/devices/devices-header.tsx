import type { Device } from '@tsynapse/api';
import { Plus, RefreshCw } from '@tamagui/lucide-icons';
import { IconButton, Problem, scale } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { Text, YStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { openSheet } from '@/sheets/open-sheet';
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
    <PageColumn
      kind="list"
      flexDirection="row"
      items="center"
      justify="space-between"
      minH={scale.size.true}
    >
      <YStack flex={1} role="status" px="$1">
        <Text fontSize="$2" color="$textMuted">
          {`${online} online · ${own.length - online} offline`}
        </Text>
        {outdatedSince ? (
          <Problem lasts>
            {`Not updated since ${clockTime(outdatedSince, now)}. The hub does not hear from Tailscale.`}
          </Problem>
        ) : null}
      </YStack>
      <PresenceButton devices={devices} />
      <IconButton
        label="Add a computer"
        icon={Plus}
        onPress={() => void openSheet('add-computer-sheet')}
      />
      {Platform.OS === 'web' ? (
        <IconButton label="Refresh" icon={RefreshCw} busy={refreshing} onPress={onRefresh} />
      ) : null}
    </PageColumn>
  );
}
