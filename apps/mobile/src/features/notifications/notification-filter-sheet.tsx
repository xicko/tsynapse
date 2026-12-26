import { Ban, Check, X } from '@tamagui/lucide-icons';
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
} from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';
import { closeSheets } from '@/navigation/close-sheets';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { deviceChoices } from './device-choices';
import {
  noFilter,
  periods,
  platforms,
  type NotificationFilter,
  type Platform,
} from './notification-filter';

const sheetId = 'notification-filter-sheet';

declare module 'react-native-actions-sheet' {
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
  const change = (part: Partial<NotificationFilter>) =>
    setFilter((current) => ({ ...current, ...part }));
  const apply = () => void SheetManager.hide(sheetId, { payload: filter });
  const { app, platform, deviceIds, period, onlyOpen } = filter;
  const choices = deviceChoices(devices, { platform, chosen: deviceIds });

  return (
    <BottomSheet id={sheetId} title="Filter" inWideWindow="panel">
      <SheetScroll>
        {app ? (
          <Button
            self="flex-start"
            maxW="100%"
            px="$3"
            iconAfter={X}
            aria-label={`Remove filter App: ${app.name}`}
            onPress={() => change({ app: undefined })}
          >
            <Button.Text shrink={1} numberOfLines={1}>{`App: ${app.name}`}</Button.Text>
          </Button>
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
          choices={periods}
          selected={period}
          onSelect={(value) => change({ period: value })}
        />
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
