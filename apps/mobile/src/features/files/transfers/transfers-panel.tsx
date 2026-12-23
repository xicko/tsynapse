import { useState } from 'react';
import { FlatList, useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { columnStyle } from '@/components/page-column';
import { useNow } from '@/time/use-now';

import { GroupRow } from './group-row';
import { groupsOf, type TransferEntry } from './grouped-transfers';
import { hasProblem, isSaved, type Transfer } from './transfer';
import { TransferRow } from './transfer-row';
import { useGroupSpeeds, useTransfers } from './use-transfers';

const shareOfScreen = 0.4;
const rowGap = 8;

type PanelRow =
  | { readonly key: string; readonly entry: TransferEntry; readonly inside: readonly Transfer[] }
  | { readonly key: string; readonly transfer: Transfer; readonly indented: boolean };

const isWorthShowing = (transfer: Transfer) =>
  hasProblem(transfer) ||
  (transfer.record.kind === 'download' && transfer.phase.name === 'finished' && !isSaved(transfer));

function rowsOf(entry: TransferEntry, open: boolean): readonly PanelRow[] {
  const { key, group, transfers } = entry;
  if (!group) {
    return transfers.map((transfer) => ({ key, transfer, indented: false }));
  }
  const inside = transfers.filter(isWorthShowing);
  const shown = open ? inside : [];
  return [
    { key, entry, inside },
    ...shown.map((transfer) => ({ key: transfer.record.id, transfer, indented: true })),
  ];
}

export function TransfersPanel() {
  const { height } = useWindowDimensions();
  const now = useNow();
  const transfers = useTransfers();
  const speeds = useGroupSpeeds();
  const [opened, setOpened] = useState<ReadonlySet<string>>(new Set());
  if (transfers.length === 0) return null;

  const toggle = (key: string) =>
    setOpened((before) => {
      const after = new Set(before);
      if (!after.delete(key)) after.add(key);
      return after;
    });

  return (
    <FlatList
      aria-label="Transfers"
      style={{ flexGrow: 0, flexShrink: 0, maxHeight: height * shareOfScreen }}
      contentContainerStyle={columnStyle('list')}
      data={groupsOf(transfers).flatMap((entry) => rowsOf(entry, opened.has(entry.key)))}
      keyExtractor={({ key }) => key}
      renderItem={({ item }) => (
        <View pb={rowGap} pl={'indented' in item && item.indented ? '$5' : 0}>
          {'transfer' in item ? (
            <TransferRow transfer={item.transfer} now={now} />
          ) : item.entry.group ? (
            <GroupRow
              group={item.entry.group}
              transfers={item.entry.transfers}
              bytesPerSecond={speeds.get(item.key)}
              now={now}
              open={opened.has(item.key)}
              foldable={item.inside.length > 0}
              onToggle={() => toggle(item.key)}
            />
          ) : null}
        </View>
      )}
    />
  );
}
