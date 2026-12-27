import { scale } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';

import { GroupRow } from './group-row';
import { groupsOf, type TransferEntry } from './grouped-transfers';
import { hasProblem, type Transfer, type TransferRecord } from './transfer';
import { TransferRow } from './transfer-row';
import { useGroupSpeeds, useTransfers } from './use-transfers';

const rowGap = scale.space[2];

export type TransferListRow =
  | { readonly key: string; readonly entry: TransferEntry; readonly inside: readonly Transfer[] }
  | { readonly key: string; readonly transfer: Transfer; readonly indented: boolean };

function rowsOf(entry: TransferEntry, open: boolean): readonly TransferListRow[] {
  const { key, group, transfers } = entry;
  if (!group) return transfers.map((transfer) => ({ key, transfer, indented: false }));
  const inside = transfers.filter(hasProblem);
  const shown = open ? inside : [];
  return [
    { key, entry, inside },
    ...shown.map((transfer) => ({ key: transfer.record.id, transfer, indented: true })),
  ];
}

const isFinished = ({ transfers }: TransferEntry) =>
  transfers.every(({ phase }) => phase.name === 'finished');

export function useTransferListRows(kind: TransferRecord['kind']) {
  const transfers = useTransfers();
  const speeds = useGroupSpeeds();
  const [opened, setOpened] = useState<ReadonlySet<string>>(new Set());

  const toggle = (key: string) =>
    setOpened((before) => {
      const after = new Set(before);
      if (!after.delete(key)) after.add(key);
      return after;
    });

  const entries = groupsOf(transfers.filter(({ record }) => record.kind === kind));
  const finished = entries.filter(isFinished);
  const rows = entries
    .filter((entry) => !isFinished(entry))
    .flatMap((entry) => rowsOf(entry, opened.has(entry.key)));

  const draw = (row: TransferListRow, now: number) => (
    <View pb={rowGap} pl={'indented' in row && row.indented ? '$5' : 0}>
      {'transfer' in row ? (
        <TransferRow transfer={row.transfer} now={now} />
      ) : row.entry.group ? (
        <GroupRow
          group={row.entry.group}
          transfers={row.entry.transfers}
          bytesPerSecond={speeds.get(row.key)}
          now={now}
          open={opened.has(row.key)}
          foldable={row.inside.length > 0}
          onToggle={() => toggle(row.key)}
        />
      ) : null}
    </View>
  );

  return { rows, finished, draw };
}
