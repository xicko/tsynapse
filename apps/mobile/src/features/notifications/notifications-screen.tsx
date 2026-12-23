import type { Notification } from '@tsynapse/api';
import { Filter } from '@tamagui/lucide-icons';
import { Button, SearchField } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { View, XStack } from 'tamagui';

import { useSettled } from '@/components/use-settled';
import { PhoneTrouble } from '@/features/services/phone-trouble';
import { readingWidth } from '@/queries/feed-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { ActiveFilters } from './active-filters';
import { filterQuery, noFilter } from './notification-filter';
import { NotificationList } from './notification-list';
import { SenderProblems } from './sender-problems';
import { usePutAway } from './use-put-away';

export function NotificationsScreen() {
  const [filter, setFilter] = useState(noFilter);
  const { nameOf } = useTailnetDevices();
  const { away, putAway } = usePutAway();
  const now = useNow();
  const search = useSettled(filter.search);

  const chooseFilter = async () => {
    const chosen = await SheetManager.show('notification-filter-sheet', { payload: { filter } });
    if (chosen) setFilter(chosen);
  };

  const open = async (notification: Notification) => {
    const app = await SheetManager.show('notification-sheet', { payload: { notification } });
    if (app) setFilter({ ...noFilter, app });
  };

  return (
    <View flex={1} bg="$background">
      <PhoneTrouble />
      <View flex={1} gap="$2" px="$3">
        <XStack gap="$2" width="100%" maxW={readingWidth} self="center">
          <SearchField
            label="Search notifications"
            value={filter.search}
            onChange={(text) => setFilter((current) => ({ ...current, search: text }))}
          />
          <Button
            width={44}
            height={44}
            p={0}
            aria-label="Filter"
            icon={Filter}
            onPress={() => void chooseFilter()}
          />
        </XStack>
        <ActiveFilters filter={filter} deviceName={nameOf} onChange={setFilter} />
        <SenderProblems now={now} />
        <NotificationList
          query={filterQuery({ ...filter, search }, now)}
          now={now}
          deviceName={nameOf}
          away={away}
          onOpen={(notification) => void open(notification)}
          onAway={putAway}
        />
      </View>
    </View>
  );
}
