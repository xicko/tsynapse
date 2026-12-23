import { MonitorCheck } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { timeAgo } from '@/time/format-time';

import { useArrivals } from './arrivals-queries';
import { useDeviceName } from './files-queries';

export function LatestArrival({ now }: { readonly now: number }) {
  const latest = useArrivals().data?.[0];
  const target = useDeviceName(latest?.recipientId) ?? 'another device';
  return (
    <Reveal open={latest !== undefined} inGap="$3">
      <Group>
        <Row
          icon={MonitorCheck}
          title="Sent to devices"
          detail={latest && `Last one to ${target}, ${timeAgo(latest.arrivedAt, now)}`}
          onPress={() => void SheetManager.show('arrivals-sheet')}
        />
      </Group>
    </Reveal>
  );
}
