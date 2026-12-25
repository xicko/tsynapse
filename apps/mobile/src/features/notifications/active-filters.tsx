import { Button, Reveal } from '@tsynapse/ui';
import { X } from '@tamagui/lucide-icons';
import { ScrollView } from 'react-native';
import { XStack } from 'tamagui';

import { activeFilters, noFilter, type NotificationFilter } from './notification-filter';

type ActiveFiltersProps = {
  readonly filter: NotificationFilter;
  readonly deviceName: (deviceId: string) => string | undefined;
  readonly onChange: (filter: NotificationFilter) => void;
};

export function ActiveFilters({ filter, deviceName, onChange }: ActiveFiltersProps) {
  const active = activeFilters(filter, deviceName);
  return (
    <Reveal open={active.length > 0} inGap="$2">
      <ScrollView horizontal showsHorizontalScrollIndicator={false} style={{ flexGrow: 0 }}>
        <XStack gap="$2" items="center">
          {active.map(({ key, label, without }) => (
            <Button
              key={key}
              maxW={280}
              px="$3"
              aria-label={`Remove filter ${label}`}
              iconAfter={X}
              onPress={() => onChange(without)}
            >
              <Button.Text shrink={1} numberOfLines={1}>
                {label}
              </Button.Text>
            </Button>
          ))}
          <Button
            look="outline"
            px="$3"
            onPress={() => onChange({ ...noFilter, search: filter.search })}
          >
            Clear all
          </Button>
        </XStack>
      </ScrollView>
    </Reveal>
  );
}
