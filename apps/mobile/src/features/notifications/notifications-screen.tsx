import { Filter } from '@tamagui/lucide-icons';
import { Button, SearchField } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { View, XStack } from 'tamagui';

import { useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn } from '@/components/page-column';
import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { PhoneTrouble } from '@/features/services/phone-trouble';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { ActiveFilters } from './active-filters';
import { addressOfFilter, filterFromAddress } from './filter-address';
import { filterQuery, noFilter, type NotificationApp } from './notification-filter';
import { NotificationList } from './notification-list';
import { SenderProblems } from './sender-problems';
import { usePutAway } from './use-put-away';

export function NotificationsScreen() {
  const address = useLocalSearchParams();
  const [filter, setFilter] = useState(() => filterFromAddress(address));
  const { nameOf } = useTailnetDevices();
  const { away, putAway } = usePutAway();
  const now = useNow();
  const search = useSettled(filter.search);
  useKeepInAddress(addressOfFilter({ ...filter, search }));

  const chooseFilter = async () => {
    const chosen = await SheetManager.show('notification-filter-sheet', { payload: { filter } });
    if (chosen) setFilter(chosen);
  };

  const showOnly = (app: NotificationApp) => setFilter({ ...noFilter, app });
  const open = async (notificationId: string) => {
    const app = await SheetManager.show('notification-sheet', { payload: { notificationId } });
    if (app) showOnly(app);
  };
  useItemToOpen((notificationId) => void open(notificationId));

  return (
    <View flex={1} bg="$background">
      <PhoneTrouble />
      <View flex={1} gap="$2">
        <PageColumn kind="list" gap="$2">
          <XStack gap="$2">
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
        </PageColumn>
        <NotificationList
          query={filterQuery({ ...filter, search }, now)}
          now={now}
          deviceName={nameOf}
          away={away}
          onOpen={({ id }) => void open(id)}
          onOnly={showOnly}
          onAway={putAway}
        />
      </View>
    </View>
  );
}
