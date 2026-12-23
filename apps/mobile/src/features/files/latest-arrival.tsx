import { MonitorCheck } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { timeAgo } from '@/time/format-time';

import { useArrivals } from './arrivals-queries';
import { useDeviceName } from './files-queries';

export function LatestArrival({ now }: { readonly now: number }) {
  const latest = useArrivals().data?.[0];
  const computer = useDeviceName(latest?.recipientId) ?? 'a computer';
  if (!latest) return null;
  return (
    <Group>
      <Row
        icon={MonitorCheck}
        title="Sent to computers"
        detail={`Last one to ${computer}, ${timeAgo(latest.arrivedAt, now)}`}
        onPress={() => void SheetManager.show('arrivals-sheet')}
      />
    </Group>
  );
}
