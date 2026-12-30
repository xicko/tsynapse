import { t } from '@lingui/core/macro';
import { Filter, Trash2 } from '@tamagui/lucide-icons';
import { IconButton, Reveal, SearchField, Swap } from '@tsynapse/ui';
import { useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { View, XStack } from 'tamagui';

import { useKeepInAddress } from '@/components/keep-in-address';
import { PageColumn } from '@/components/page-column';
import { useItemToOpen } from '@/components/use-item-to-open';
import { useSettled } from '@/components/use-settled';
import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { PhoneTrouble } from '@/features/services/phone-trouble';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { leaveShown } from '@/navigation/details/leave-shown';
import { showItem, useShownItem } from '@/navigation/details/shown-item';
import { hasDetails } from '@/navigation/layout-store';
import { ArrivesTogether } from '@/queries/arrives-together';
import { SelectionBar, selectionMenu } from '@/selection/selection-bar';
import { useSelection } from '@/selection/use-selection';
import { openSheet } from '@/sheets/open-sheet';
import { useToday } from '@/time/use-now';

import { ActiveFilters } from './active-filters';
import { addressOfFilter, filterFromAddress } from './filter-address';
import { filterQuery, noFilter, type NotificationApp } from './notification-filter';
import { NotificationList } from './notification-list';
import { NotificationPage } from './notification-page';
import { useAway, usePutAway } from './notification-removal';
import { NotificationsPageShape } from './notifications-shape';
import { SenderProblems } from './sender-problems';
import { entriesIn, useNotificationRows } from './use-notification-rows';

type Ids = readonly string[];

const nobody = () => undefined;

const noNotification = {
  title: t`Choose a notification`,
  message: t`Its whole text appears here. The arrow keys move through the list.`,
};

export function NotificationsScreen() {
  const address = useLocalSearchParams();
  const [filter, setFilter] = useState(() => filterFromAddress(address, Date.now()));
  const { devices, nameOf } = useTailnetDevices();
  const away = useAway();
  const putAway = usePutAway();
  const today = useToday();
  const search = useSettled(filter.search);
  useKeepInAddress(addressOfFilter({ ...filter, search }));

  const chooseFilter = async () => {
    const chosen = await openSheet('notification-filter-sheet', { filter });
    if (chosen) setFilter(chosen);
  };

  const showOnly = (app: NotificationApp) => setFilter({ ...noFilter, app });
  const { shown, isShown } = useShownItem();
  const open = async (notificationId: string) => {
    if (hasDetails()) {
      showItem(notificationId);
      return;
    }
    const app = await openSheet('notification-sheet', { notificationId });
    if (app) showOnly(app);
  };
  const goOnWithout = (chosen: Ids, everyCopy: Ids = list.withCopies(chosen)) => {
    const leave = shown && everyCopy.includes(shown) ? leaveShown() : undefined;
    putAway(chosen, everyCopy);
    leave?.();
  };
  useItemToOpen((notificationId) => void open(notificationId));

  const query = filterQuery({ ...filter, search });
  const ofOneDevice = query.deviceId?.length === 1;
  const isFiltered = Object.keys(query).length > 0;
  const list = useNotificationRows(query, away, today);
  const isBare = !isFiltered && filter.search === '' && list.feed.items?.length === 0;
  const selection = useSelection(entriesIn(list.rows), shown);
  const deleteChosen = () => {
    selection.clear();
    goOnWithout(selection.ids);
  };
  const actions = [
    { name: 'delete', label: t`Delete`, icon: Trash2, danger: true, run: deleteChosen },
  ];

  return (
    <ListAndDetails
      shown={shown && away.has(shown) ? undefined : shown}
      nothing={noNotification}
      details={(id) => (
        <NotificationPage
          notificationId={id}
          onOnly={showOnly}
          onDelete={(everyCopy) => goOnWithout([id], everyCopy)}
        />
      )}
    >
      <PhoneTrouble />
      <ArrivesTogether loading={t`Loading notifications…`} shape={<NotificationsPageShape />}>
        <View flex={1} gap="$2">
          <PageColumn kind="list" gap="$2">
            <Reveal open={selection.choosing || !isBare} inGap="$2">
              <Swap at={selection.choosing ? 'selection' : 'search'}>
                {selection.choosing ? (
                  <SelectionBar selection={selection} actions={actions} />
                ) : (
                  <XStack gap="$2">
                    <SearchField
                      label={t`Search notifications`}
                      value={filter.search}
                      onChange={(text) => setFilter((current) => ({ ...current, search: text }))}
                    />
                    <IconButton
                      label={t`Filter`}
                      icon={Filter}
                      look="secondary"
                      onPress={() => void chooseFilter()}
                    />
                  </XStack>
                )}
              </Swap>
            </Reveal>
            <ActiveFilters
              filter={filter}
              devices={devices}
              deviceName={nameOf}
              now={today}
              onChange={setFilter}
            />
          </PageColumn>
          <NotificationList
            list={list}
            filtered={isFiltered}
            selection={selection}
            selectionActions={selectionMenu(selection, actions)}
            deviceName={ofOneDevice ? nobody : nameOf}
            isShown={isShown}
            onOpen={(id) => void open(id)}
            onOnly={showOnly}
            onAway={(ids) => goOnWithout(ids)}
          />
          <SenderProblems />
        </View>
      </ArrivesTogether>
    </ListAndDetails>
  );
}
