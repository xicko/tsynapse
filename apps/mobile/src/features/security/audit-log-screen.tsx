import { t } from '@lingui/core/macro';
import type { AuditEntry } from '@tsynapse/api';
import { InfoRow, Text } from '@tsynapse/ui';
import type { PictureName } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { View } from 'tamagui';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { GroupedList } from '@/queries/grouped-list';
import { withRows } from '@/queries/with-data';
import { clockOf } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { daysOf } from './event-facts';
import { useAuditLog } from './security-queries';

const icons: Readonly<Partial<Record<string, PictureName>>> = {
  adb: 'phone',
  agent: 'agents',
  backups: 'backup',
  file: 'folder',
  folder: 'folder',
  job: 'schedule',
  notification: 'notifications',
  notifications: 'notifications',
  terminal: 'shell',
  tmux: 'shell',
};

const iconOf = (action: string): PictureName => icons[action.split('.')[0] ?? ''] ?? 'devices';

const outcomes: Readonly<Partial<Record<string, string>>> = {
  refused: t`Refused`,
  failed: t`Did not work`,
  unanswered: t`No answer, so it may have worked`,
};

type EntryProps = {
  readonly entry: AuditEntry;
  readonly devices: ReturnType<typeof useTailnetDevices>;
};

function EntryRow({ entry, devices }: EntryProps) {
  const { at, action, title, deviceId, target, outcome } = entry;
  const about = target === deviceId ? undefined : devices.devices.find(({ id }) => id === target);
  const by = deviceId ? devices.nameOf(deviceId) : t`The hub by itself`;
  return (
    <InfoRow
      title={title || action}
      detail={[clockOf(new Date(at)), by, about?.displayName].filter(Boolean).join(' · ')}
      problem={outcomes[outcome]}
      icon={iconOf(action)}
    />
  );
}

export function AuditLogScreen() {
  const query = useAuditLog();
  const devices = useTailnetDevices();
  const now = useNow();
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={devices.isLoading ? withRows<AuditEntry>(query, undefined) : query}
        header={
          <Text px="$1" pb="$4" fontSize="$2" color="$textMuted">
            {t`Who opened, allowed or changed something in the last 180 days. Texts, commands and names of files are not in here.`}
          </Text>
        }
        loading={t`Loading what was done…`}
        shape={<SkeletonGroup heading icon />}
        failed={t`Could not load what was done`}
        empty={{
          title: t`Nothing was done yet`,
          message: t`What a device or the hub does appears here, such as a computer that was woken.`,
          isPlain: true,
        }}
        keyOf={(entry) => entry.id}
        groupsOf={(entries) => daysOf(entries, ({ at }) => at, now)}
        renderItem={(entry) => <EntryRow entry={entry} devices={devices} />}
      />
    </View>
  );
}
