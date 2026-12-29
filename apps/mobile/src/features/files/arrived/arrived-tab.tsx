import { t } from '@lingui/core/macro';
import { useEffect } from 'react';
import { FlatList } from 'react-native';
import { View } from 'tamagui';

import { EmptyPage } from '@/components/empty-page';
import { columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import {
  GroupedRowView,
  groupedRows,
  type GroupedRow,
  type ItemGroup,
} from '@/queries/grouped-list';
import { MovingRowView } from '@/queries/moving-row-view';
import { useMovingRows } from '@/queries/use-moving-rows';
import { useNow } from '@/time/use-now';

import { ListCaption } from '../list-caption';
import { downloadStore } from '../on-device/downloads';
import { useTransferListRows, type TransferListRow } from '../transfers/transfer-list-rows';
import type { Transfer } from '../transfers/transfer';
import { useTransfers } from '../transfers/use-transfers';
import { UploadButton } from '../upload-button';
import { ArrivedRow } from './arrived-row';
import { hasArrived, useSeenArrivalsStore } from './seen-arrivals';
import type { Arrived } from './open-kept';
import { useArrivedActions } from './use-arrived-actions';

type ArrivedListRow = TransferListRow | GroupedRow<Arrived>;

const isArrived = (transfer: Transfer): transfer is Arrived => hasArrived(transfer);
const keyOf = ({ key }: ArrivedListRow) => key;

function groupsOf(arrived: readonly Arrived[]): readonly ItemGroup<Arrived>[] {
  const alone: Arrived[] = [];
  const together = new Map<string, Arrived[]>();
  for (const one of arrived) {
    const { group } = one.record;
    if (!group) alone.push(one);
    else together.set(group.name, [...(together.get(group.name) ?? []), one]);
  }
  return [{ items: alone }, ...[...together].map(([label, items]) => ({ label, items }))];
}

function useSeeAll(arrived: readonly Arrived[]): void {
  const see = useSeenArrivalsStore((state) => state.see);
  const ids = arrived.map(({ record }) => record.id).join('\n');
  useEffect(() => see(ids ? ids.split('\n') : []), [see, ids]);
}

export function ArrivedTab() {
  const now = useNow();
  const { clear } = useArrivedActions();
  const active = useTransferListRows('download');
  const arrived = useTransfers()
    .filter(isArrived)
    .sort((one, other) => other.record.startedAt - one.record.startedAt);
  useSeeAll(arrived);
  const { rows, markClosed } = useMovingRows<ArrivedListRow>({
    rows: [...active.rows, ...groupedRows(groupsOf(arrived), ({ record }) => record.id)],
    keyOf,
  });
  return (
    <View flex={1} minH={0}>
      <FlatList
        aria-label={t`Files that arrived`}
        data={rows}
        keyExtractor={({ key }) => key}
        contentContainerStyle={{
          flexGrow: 1,
          paddingTop: pageEdge,
          paddingBottom: spaceBelow,
          ...columnStyle('list'),
        }}
        ListHeaderComponent={
          arrived.length > 0 ? (
            <ListCaption
              text={t`On this device`}
              clearLabel={t`Clear all files that arrived`}
              onClear={() => void clear(arrived)}
            />
          ) : undefined
        }
        ListEmptyComponent={
          downloadStore ? (
            <EmptyPage
              title={t`Nothing arrived`}
              message={t`Files that were sent to this device, or that you download here, are listed here.`}
            />
          ) : (
            <EmptyPage
              title={t`Nothing is being downloaded`}
              message={t`A finished file is in the Downloads folder of this computer.`}
            />
          )
        }
        renderItem={({ item: { key, row, moves } }) => (
          <MovingRowView moves={moves} onClosed={() => markClosed(key)}>
            {'item' in row || 'label' in row ? (
              <GroupedRowView
                row={row}
                renderItem={(one) => <ArrivedRow arrived={one} now={now} />}
              />
            ) : (
              active.draw(row, now)
            )}
          </MovingRowView>
        )}
      />
      <UploadButton />
    </View>
  );
}
