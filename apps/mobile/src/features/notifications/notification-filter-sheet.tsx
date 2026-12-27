import { Ban } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  type Choice,
  ChoiceGroup,
  Group,
  MultiChoiceGroup,
  PlatformIcon,
  Row,
  scale,
  SheetButton,
  SheetButtons,
  SwitchRow,
} from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { MomentSpanField } from '@tsynapse/ui/dates/moment-span-field';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { router } from 'expo-router';
import { useState } from 'react';
import { XStack } from 'tamagui';

import { momentText } from '@/features/later/moments';
import { closeSheets } from '@/navigation/close-sheets';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { deviceChoices } from './device-choices';
import { noFilter, platforms, type NotificationFilter, type Platform } from './notification-filter';
import { quickRanges } from './time-range';

const sheetId = 'notification-filter-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'notification-filter-sheet': SheetDefinition<{
      payload: { readonly filter: NotificationFilter };
      returnValue: NotificationFilter | undefined;
    }>;
  }
}

const platformChoices: readonly Choice<Platform | 'all'>[] = [
  { value: 'all', label: 'All' },
  ...platforms.map(({ value, label }) => ({
    value,
    label,
    icon: <PlatformIcon platform={value} size={scale.icon.standard} />,
  })),
];

async function showBlocked() {
  await closeSheets();
  router.push('/notifications/blocked');
}

export function NotificationFilterSheet({ payload }: SheetProps<'notification-filter-sheet'>) {
  const [filter, setFilter] = useState(payload?.filter ?? noFilter);
  const { devices } = useTailnetDevices();
  const now = useNow();
  const change = (part: Partial<NotificationFilter>) =>
    setFilter((current) => ({ ...current, ...part }));
  const apply = () => void SheetManager.hide(sheetId, { payload: filter });
  const { app, platform, deviceIds, time, onlyOpen } = filter;
  const choices = deviceChoices(devices, { platform, chosen: deviceIds });

  return (
    <BottomSheet id={sheetId} title="Filter" inWideWindow="panel">
      {app ? (
        <XStack>
          <Chip
            label={`App: ${app.name}`}
            name={`Remove filter App: ${app.name}`}
            onRemove={() => change({ app: undefined })}
          />
        </XStack>
      ) : null}
      <ChoiceGroup
        label="OS platform"
        choices={platformChoices}
        selected={platform ?? 'all'}
        onSelect={(value) => change({ platform: value === 'all' ? undefined : value })}
      />
      {choices.length > 0 ? (
        <MultiChoiceGroup
          label="Devices"
          choices={choices}
          selected={deviceIds}
          onChange={(ids) => change({ deviceIds: ids })}
        />
      ) : null}
      <MomentSpanField
        label="Time range"
        value={time}
        latest={momentText(now)}
        quick={quickRanges(now)}
        onChange={(range) => change({ time: range })}
      />
      <Group>
        <SwitchRow
          label="Only what is still open"
          value={onlyOpen}
          onChange={(value) => change({ onlyOpen: value })}
        />
      </Group>
      <Group>
        <Row title="Blocked apps and words" icon={Ban} onPress={() => void showBlocked()} />
      </Group>
      <SheetButtons>
        <SheetButton icon="takeBack" onPress={() => change({ ...noFilter, search: filter.search })}>
          Reset
        </SheetButton>
        <SheetButton look="primary" icon="agree" onPress={apply}>
          Apply
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
