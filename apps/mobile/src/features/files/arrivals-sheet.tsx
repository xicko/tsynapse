import type { FileArrival } from '@tsynapse/api';
import { Folder, Trash2 } from '@tamagui/lucide-icons';
import { BottomSheet, Button, confirm, EmptyState, Section, showToast } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { OpenReceiveFolder } from '@/features/settings/open-receive-folder';
import { failureMessage } from '@/hub/failure';
import { loadMore } from '@/queries/load-more';
import { QueryView } from '@/queries/query-view';
import { clockOf } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { arrivalsByDay } from './arrivals-by-day';
import { useArrivals, useClearArrivals } from './arrivals-queries';
import { groupCount } from './entry-text';
import { formatBytes } from './file-facts';
import { FileRow } from './file-row';
import { useDeviceName } from './files-queries';

const sheetId = 'arrivals-sheet';

const ways = { direct: 'directly', hub: 'through the hub' } as const;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'arrivals-sheet': SheetDefinition;
  }
}

function ArrivalRow({ arrival }: { readonly arrival: FileArrival }) {
  const { name, senderId, recipientId, sizeBytes, way, arrivedAt, group } = arrival;
  const from = useDeviceName(senderId) ?? 'another device';
  const to = useDeviceName(recipientId) ?? 'another device';
  const time = clockOf(new Date(arrivedAt));
  const amount = group ? groupCount(group) : formatBytes(sizeBytes);
  const detail = `${time} · ${amount} · ${from} → ${to}, ${ways[way]}`;
  return (
    <FileRow whole name={group?.name ?? name} icon={group ? Folder : undefined} detail={detail} />
  );
}

function ClearButton() {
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
      onSuccess: () => void SheetManager.hide(sheetId),
      onError: (error) =>
        showToast({ title: 'Not cleared', message: failureMessage(error), tone: 'error' }),
    });
  };
  return (
    <Button
      justify="flex-start"
      look="dangerSoft"
      icon={<Trash2 color="$dangerText" />}
      busy={isPending}
      onPress={() => void clear()}
    >
      <Text color="$dangerText">{isPending ? 'Clearing…' : 'Clear this list'}</Text>
    </Button>
  );
}

export function ArrivalsSheet() {
  const now = useNow();
  const arrivals = useArrivals();
  return (
    <BottomSheet id={sheetId} title="Sent to devices" subtitle="In the last 30 days">
      <QueryView query={arrivals} loading="Loading…" failed="Could not load what was sent">
        {(items) =>
          items.length === 0 ? (
            <EmptyState
              title="Nothing was sent"
              message="Files that reach the computer or phone they were sent to are listed here."
            />
          ) : (
            <SheetScroll>
              {arrivalsByDay(items, now).map(({ name, arrivals: ofDay }) => (
                <Section key={name} label={name}>
                  {ofDay.map((arrival) => (
                    <ArrivalRow key={arrival.id} arrival={arrival} />
                  ))}
                </Section>
              ))}
              {arrivals.hasNextPage ? (
                <Button busy={arrivals.isFetchingNextPage} onPress={() => void loadMore(arrivals)}>
                  Show older ones
                </Button>
              ) : null}
              <ClearButton />
            </SheetScroll>
          )
        }
      </QueryView>
      <OpenReceiveFolder />
    </BottomSheet>
  );
}
