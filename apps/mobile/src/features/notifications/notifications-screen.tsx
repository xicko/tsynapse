import type { Notification } from '@tsynapse/api';
import { Ban, Filter } from '@tamagui/lucide-icons';
import { FloatingButton, FloatingButtons } from '@tsynapse/ui';
import { hashKey } from '@tanstack/react-query';
import { useState } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { View } from 'tamagui';

import { useNow } from '@/features/devices/use-now';
import { PhoneTrouble } from '@/features/services/phone-trouble';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';

import { ActiveFilters } from './active-filters';
import { filterQuery, noFilter } from './notification-filter';
import { NotificationList } from './notification-list';
import { SenderProblems } from './sender-problems';

export function NotificationsScreen() {
  const [filter, setFilter] = useState(noFilter);
  const { nameOf } = useTailnetDevices();
  const now = useNow();
  const query = filterQuery(filter, now);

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
      <View flex={1} gap="$3" px="$3">
        <ActiveFilters filter={filter} deviceName={nameOf} onChange={setFilter} />
        <SenderProblems now={now} />
        <NotificationList
          key={hashKey([query])}
          query={query}
          now={now}
          deviceName={nameOf}
          onOpen={(notification) => void open(notification)}
        />
      </View>
      <FloatingButtons>
        <FloatingButton
          label="Block rules"
          icon={Ban}
          onPress={() => void SheetManager.show('notification-rules-sheet')}
        />
        <FloatingButton
          label="Search and filter"
          icon={Filter}
          onPress={() => void chooseFilter()}
        />
      </FloatingButtons>
    </View>
  );
}
