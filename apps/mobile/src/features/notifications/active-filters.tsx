import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Reveal } from '@tsynapse/ui';
import { Chip } from '@tsynapse/ui/choices/chip';
import { FilterX } from '@tamagui/lucide-icons';
import { ScrollView } from 'react-native';
import { XStack } from 'tamagui';

import { QuietButton } from '@/components/quiet-button';
import { FaceInChip } from '@/features/devices/face-in-chip';

import { activeFilters, noFilter, type NotificationFilter } from './notification-filter';

type ActiveFiltersProps = {
  readonly filter: NotificationFilter;
  readonly devices: readonly Device[];
  readonly deviceName: (deviceId: string) => string | undefined;
  readonly now: number;
  readonly onChange: (filter: NotificationFilter) => void;
};

export function ActiveFilters({ filter, devices, deviceName, now, onChange }: ActiveFiltersProps) {
  const active = activeFilters(filter, deviceName, now);
  return (
    <Reveal open={active.length > 0} inGap="$2">
      <ScrollView horizontal showsHorizontalScrollIndicator={false} style={{ flexGrow: 0 }}>
        <XStack gap="$2" items="center">
          {active.map(({ key, label, deviceId, without }) => (
            <Chip
              key={key}
              label={label}
              {...(deviceId
                ? { icon: <FaceInChip device={devices.find(({ id }) => id === deviceId)} /> }
                : {})}
              name={t`Remove filter ${label}`}
              onRemove={() => onChange(without)}
            />
          ))}
          <QuietButton
            icon={FilterX}
            onPress={() => onChange({ ...noFilter, search: filter.search })}
          >
            {t`Clear all`}
          </QuietButton>
        </XStack>
      </ScrollView>
    </Reveal>
  );
}
