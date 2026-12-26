import { MonitorCheck } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { useFolders } from '@/features/folders/folder-queries';
import { FoldersRow } from '@/features/folders/folders-row';
import { timeAgo } from '@/time/format-time';

import { useArrivals } from './arrivals-queries';
import { useDeviceName } from './files-queries';

export function MoreFiles({ now }: { readonly now: number }) {
  const latest = useArrivals().data?.[0];
  const target = useDeviceName(latest?.recipientId) ?? 'another device';
  const knowsFolders = useFolders().data !== undefined;
  return (
    <Reveal open={latest !== undefined || knowsFolders} inGap="$3">
      <Group>
        {latest ? (
          <Row
            icon={MonitorCheck}
            title="Sent to devices"
            detail={`Last one to ${target}, ${timeAgo(latest.arrivedAt, now)}`}
            onPress={() => void SheetManager.show('arrivals-sheet')}
          />
        ) : null}
        {knowsFolders ? <FoldersRow /> : null}
      </Group>
    </Reveal>
  );
}
