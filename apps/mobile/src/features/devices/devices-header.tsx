import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Plus, RefreshCw } from '@tamagui/lucide-icons';
import {
  endGoesBelow,
  IconButton,
  Problem,
  Reveal,
  scale,
  Spoken,
  Text,
  textBeforeAnEnd,
} from '@tsynapse/ui';
import { Platform } from 'react-native';
import { XStack } from 'tamagui';

import { PageColumn } from '@/components/page-column';
import { AddComputerButton } from '@/features/nodes/first-computer';
import { useNewKey } from '@/keyboard/use-new-key';
import { openSheet } from '@/sheets/open-sheet';
import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ownDevices } from './device-groups';
import { useOutdatedSince } from './devices-queries';
import { PresenceButton } from './presence-button';

const addComputer = () => void openSheet('add-computer-sheet');

type DevicesHeaderProps = {
  readonly devices: readonly Device[];
  readonly hasComputers: boolean;
  readonly refreshing: boolean;
  readonly onRefresh: () => void;
};

export function DevicesHeader({
  devices,
  hasComputers,
  refreshing,
  onRefresh,
}: DevicesHeaderProps) {
  useNewKey(addComputer);
  const own = ownDevices(devices);
  const online = own.filter((device) => device.online).length;
  const outdatedSince = useOutdatedSince();
  const now = useNow();
  return (
    <PageColumn
      kind="list"
      flexDirection="row"
      items="center"
      minH={scale.size.true}
      {...endGoesBelow}
    >
      <Spoken role="status" onlyChanges {...textBeforeAnEnd()} px="$1">
        <Text fontSize="$2" color="$textMuted">
          {t`${online} of ${{ count: own.length }} online`}
        </Text>
        <Reveal open={outdatedSince !== undefined}>
          {outdatedSince ? (
            <Problem lasts>
              {t`Not updated since ${{ clockTime: clockTime(outdatedSince, now) }}. The hub gets no answer from Tailscale.`}
            </Problem>
          ) : null}
        </Reveal>
      </Spoken>
      <XStack ml="auto" items="center">
        {hasComputers ? (
          <>
            <PresenceButton devices={devices} />
            <IconButton label={t`Add a computer`} icon={Plus} onPress={addComputer} />
          </>
        ) : (
          <AddComputerButton />
        )}
        {Platform.OS === 'web' && hasComputers ? (
          <IconButton label={t`Refresh`} icon={RefreshCw} busy={refreshing} onPress={onRefresh} />
        ) : null}
      </XStack>
    </PageColumn>
  );
}
