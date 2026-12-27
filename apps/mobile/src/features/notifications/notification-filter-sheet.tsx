import { Ban, Check } from '@tamagui/lucide-icons';
import {
  BottomSheet,
  Button,
  type Choice,
  ChoiceGroup,
  Group,
  MultiChoiceGroup,
  PlatformIcon,
  Row,
  SheetButton,
  SheetButtons,
  SwitchRow,
  Reveal,
} from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { DateSpanField } from '@tsynapse/ui/dates/date-span-field';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';
import { router } from 'expo-router';
import { useState } from 'react';
import { XStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { closeSheets } from '@/navigation/close-sheets';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { deviceChoices } from './device-choices';
import {
  lastWeek,
  noFilter,
  periods,
  platforms,
  type NotificationFilter,
  type Platform,
} from './notification-filter';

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
    icon: <PlatformIcon platform={value} size={16} />,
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
  const { app, platform, deviceIds, period, onlyOpen } = filter;
  const choices = deviceChoices(devices, { platform, chosen: deviceIds });

  return (
    <BottomSheet id={sheetId} title="Filter" inWideWindow="panel">
      <SheetScroll>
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
        <ChoiceGroup
          label="Time range"
          choices={[...periods, { value: 'days', label: 'Own days' }]}
          selected={typeof period === 'object' ? 'days' : period}
          onSelect={(value) => change({ period: value === 'days' ? lastWeek(now) : value })}
        />
        <Reveal open={typeof period === 'object'}>
          <DateSpanField
            label="From and until"
            latest={lastWeek(now).last}
            value={typeof period === 'object' ? period : undefined}
            onChange={(days) => days && change({ period: days })}
          />
        </Reveal>
        <Group>
          <SwitchRow
            label="Only what is still open"
            hint="Hides what was opened or removed on its device"
            value={onlyOpen}
            onChange={(value) => change({ onlyOpen: value })}
          />
        </Group>
        <Group>
          <Row title="Blocked apps and words" icon={Ban} onPress={() => void showBlocked()} />
        </Group>
      </SheetScroll>
      <SheetButtons>
        <Button onPress={() => change({ ...noFilter, search: filter.search })}>Reset</Button>
        <SheetButton look="primary" icon={Check} onPress={apply}>
          Apply
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
