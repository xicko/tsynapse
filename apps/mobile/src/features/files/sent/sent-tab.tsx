import type { FileArrival } from '@tsynapse/api';
import { Folder } from '@tamagui/lucide-icons';
import { confirm, showToast } from '@tsynapse/ui';
import { LinedRow } from '@tsynapse/ui/show/line';
import { useEffect, useEffectEvent, type ReactNode } from 'react';
import { View } from 'tamagui';

import { OpenReceiveFolder } from '@/features/settings/open-receive-folder';
import { failureMessage } from '@/hub/failure';
import { GroupedRowView, groupedRows, type GroupedRow } from '@/queries/grouped-list';
import { QueryList } from '@/queries/query-list';
import { withRows } from '@/queries/with-data';
import { clockOf } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { groupCount } from '../entry-text';
import { formatBytes } from '../file-facts';
import { FileRow } from '../file-row';
import { useDeviceName } from '../files-queries';
import { ListCaption } from '../list-caption';
import { describeGroup } from '../transfers/group-text';
import type { TransferEntry } from '../transfers/grouped-transfers';
import { describeTransfer } from '../transfers/transfer-text';
import { useTransferEngine } from '../transfers/use-transfers';
import { useTransferListRows, type TransferListRow } from '../transfers/transfer-list-rows';
import { UploadButton } from '../upload-button';
import { arrivalsByDay } from './arrivals-by-day';
import { useArrivals, useClearArrivals } from './arrivals-queries';
import { SentShape } from './sent-shape';

type Sent = FileArrival | TransferEntry;
type SentListRow = TransferListRow | GroupedRow<Sent> | typeof caption;

const caption = { key: 'caption', isCaption: true } as const;

const ways = { direct: 'directly', hub: 'through the hub' } as const;

function SentFrame({ children }: { readonly children: ReactNode }) {
  return (
    <View px="$4" py="$2.5" borderTopWidth="$line.hairline" borderColor="$borderColor">
      {children}
    </LinedRow>
  );
}

const clocksDiffer = 10 * 60_000;

const nothingSent = {
  title: 'Nothing was sent',
  message: 'Files that arrived elsewhere are listed here.',
};

const keyOf = (sent: Sent) => ('key' in sent ? `here ${sent.key}` : sent.id);

function isListed({ group, transfers }: TransferEntry, arrivals: readonly FileArrival[]): boolean {
  const record = transfers[0]?.record;
  if (record?.kind !== 'upload' || !record.recipientId) return false;
  const { recipientId, name, sizeBytes, way = 'hub', startedAt } = record;
  return arrivals.some((arrival) => {
    if (arrival.recipientId !== recipientId) return false;
    if (group) return arrival.group?.key === group.key;
    const isSameFile = arrival.name === name && arrival.sizeBytes === sizeBytes;
    const cameAfterwards = Date.parse(arrival.arrivedAt) >= startedAt - clocksDiffer;
    return isSameFile && arrival.way === way && (way === 'direct' || cameAfterwards);
  });
}

function useForgetOnceSeen(sent: readonly TransferEntry[]): void {
  const engine = useTransferEngine();
  const forget = useEffectEvent(() => {
    const ids = sent.flatMap(({ transfers }) => transfers.map(({ record }) => record.id));
    if (ids.length > 0) void engine.cancel(...ids);
  });
  useEffect(() => () => forget(), []);
}

function SentFromHere({ sent, now }: { readonly sent: TransferEntry; readonly now: number }) {
  const { group, transfers } = sent;
  const [first] = transfers;
  if (!first) return null;
  return (
    <SentFrame>
      <FileRow
        whole
        name={group?.name ?? first.record.name}
        icon={group ? Folder : undefined}
        detail={group ? describeGroup(group, transfers) : describeTransfer(first, now)}
      />
    </SentFrame>
  );
}

function SentRow({ arrival }: { readonly arrival: FileArrival }) {
  const { name, senderId, recipientId, sizeBytes, way, arrivedAt, group } = arrival;
  const from = useDeviceName(senderId) ?? 'another device';
  const to = useDeviceName(recipientId) ?? 'another device';
  const time = clockOf(new Date(arrivedAt));
  const amount = group ? groupCount(group) : formatBytes(sizeBytes);
  const detail = `${time} · ${amount} · ${from} → ${to}, ${ways[way]}`;
  return (
    <SentFrame>
      <FileRow whole name={group?.name ?? name} icon={group ? Folder : undefined} detail={detail} />
    </SentFrame>
  );
}

function SentCaption() {
  const { mutate, isPending } = useClearArrivals();
  const clear = async () => {
    const sure = await confirm({
      title: 'Clear this list?',
      message: 'The files stay where they are. The list is cleared for every device.',
      confirmLabel: 'Clear',
      destroys: true,
    });
    if (!sure) return;
    mutate(undefined, {
      onError: (error) =>
        showToast({ title: 'Not cleared', message: failureMessage(error), tone: 'error' }),
    });
  };
  return (
    <ListCaption
      text="To all devices, in the last 30 days"
      clearLabel="Clear the list of what was sent"
      busy={isPending}
      onClear={() => void clear()}
    />
  );
}

export function SentTab() {
  const now = useNow();
  const active = useTransferListRows('upload');
  const arrivals = useArrivals();
  const days = arrivals.data && arrivalsByDay(arrivals.data, now);
  const groups = days?.map(({ name, arrivals: items }) => ({ label: name, items }));
  const fromHere = active.finished.filter((entry) => !isListed(entry, arrivals.data ?? []));
  useForgetOnceSeen(active.finished);
  const hasHistory = arrivals.data !== undefined && arrivals.data.length > 0;
  const first: readonly SentListRow[] = [
    ...active.rows,
    ...groupedRows<Sent>([{ label: 'From here', items: fromHere }], keyOf),
    ...(hasHistory ? [caption] : []),
  ];

  const draw = (row: SentListRow) => {
    if ('isCaption' in row) return <SentCaption />;
    if (!('item' in row || 'label' in row)) return active.draw(row, now);
    return (
      <GroupedRowView
        row={row}
        renderItem={(sent) =>
          'key' in sent ? <SentFromHere sent={sent} now={now} /> : <SentRow arrival={sent} />
        }
      />
    );
  };

  return (
    <View flex={1} minH={0}>
      <QueryList<SentListRow>
        query={withRows(arrivals, groups && groupedRows<Sent>(groups, keyOf))}
        first={first}
        headerStays
        header={<OpenReceiveFolder />}
        loading="Loading what was sent…"
        shape={<SentShape />}
        failed="Could not load what was sent"
        empty={nothingSent}
        keyOf={({ key }) => key}
        renderItem={draw}
        minColumnWidth={Infinity}
        column="list"
        gap={0}
        shapes={1}
      />
      <UploadButton />
    </View>
  );
}
