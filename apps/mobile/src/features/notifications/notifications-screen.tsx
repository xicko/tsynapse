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
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { rememberNeighbor } from '@/navigation/details/list-keys';
import { showItem, useShownItem } from '@/navigation/details/shown-item';
import { hasDetails } from '@/navigation/layout-store';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { ActiveFilters } from './active-filters';
import { addressOfFilter, filterFromAddress } from './filter-address';
import { filterQuery, noFilter, type NotificationApp } from './notification-filter';
import { NotificationList } from './notification-list';
import { NotificationPage } from './notification-page';
import { SenderProblems } from './sender-problems';
import { usePutAway } from './use-put-away';

const noNotification = {
  title: 'Choose a notification',
  message: 'Its whole text appears here. The arrow keys move through the list.',
};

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
  const { shown, isShown } = useShownItem();
  const open = async (notificationId: string) => {
    if (hasDetails()) {
      showItem(notificationId);
      return;
    }
    const app = await SheetManager.show('notification-sheet', { payload: { notificationId } });
    if (app) showOnly(app);
  };
  const goOnWithout = (notificationIds: readonly string[]) => {
    const showNext = rememberNeighbor();
    putAway(notificationIds);
    if (shown && notificationIds.includes(shown) && !showNext()) showItem(undefined);
  };
  useItemToOpen((notificationId) => void open(notificationId));

  return (
    <ListAndDetails
      shown={shown && away.has(shown) ? undefined : shown}
      nothing={noNotification}
      details={(id) => <NotificationPage notificationId={id} onOnly={showOnly} />}
    >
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
          isShown={isShown}
          onOpen={({ id }) => void open(id)}
          onOnly={showOnly}
          onAway={goOnWithout}
        />
      </View>
    </ListAndDetails>
  );
}
