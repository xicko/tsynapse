import { ChosenMark, type MenuItem, Row, Text } from '@tsynapse/ui';

import type { Selection } from '@/selection/use-selection';
import { shortTime, timeAgo } from '@/time/format-time';
import { useClock } from '@/time/use-now';

import { groupCount, groupDelivery } from './entry-text';
import { badgeSize } from './file-badge';
import { nameOf, type StoredEntry } from './file-entries';
import { deliveryOf, expiresSoon, expiryOf, formatBytes, timeLeftOf } from './file-facts';
import { useDeviceName } from './files-queries';
import { GroupBadge } from './group-badge';
import { openEntry, useEntryMenu } from './use-entry-menu';
import { FileThumbnail } from './view/file-thumbnail';

type EntryListRowProps = {
  readonly entry: StoredEntry;
  readonly shown: boolean | undefined;
  readonly selection: Selection;
  readonly selectionActions: readonly MenuItem[];
};

function Badge({ entry }: { readonly entry: StoredEntry }) {
  if ('group' in entry) return <GroupBadge previews={entry.group.previews} />;
  return <FileThumbnail file={entry.file} />;
}

export function EntryListRow({ entry, shown, selection, selectionActions }: EntryListRowProps) {
  const { id } = entry;
  const stored = 'group' in entry ? entry.group : entry.file;
  const { sizeBytes, createdAt } = stored;
  const name = nameOf(entry);
  const sender = useDeviceName(stored.deviceId);
  const from = 'file' in entry ? (entry.file.projectName ?? sender) : sender;
  const recipient = useDeviceName(stored.recipientId);
  const delivery =
    'group' in entry ? groupDelivery(entry.group, recipient) : deliveryOf(entry.file, recipient);
  const count = 'group' in entry ? groupCount(entry.group) : undefined;
  const size = formatBytes(sizeBytes);
  const added = useClock((now) => shortTime(createdAt, now));
  const addedInWords = useClock((now) => timeAgo(createdAt, now));
  const left = useClock((now) => timeLeftOf(stored, now));
  const expires = useClock((now) => expiryOf(stored, now));
  const isUrgent = useClock((now) => expiresSoon(stored, now));
  const chosen = selection.isChosen([id]);
  const menu = useEntryMenu(entry, () => selection.choose([id]), shown);
  const facts = [count, size, from, addedInWords, delivery, expires];
  return (
    <Row
      title={name}
      titleLines={1}
      detail={[count, size, from, added, delivery].filter(Boolean).join(' · ')}
      detailLines={2}
      label={[name, ...facts].filter(Boolean).join(', ')}
      leading={chosen ? <ChosenMark size={badgeSize} /> : <Badge entry={entry} />}
      trailing={
        left ? (
          <Text fontSize="$2" color={isUrgent ? '$warningText' : '$textMuted'}>
            {left}
          </Text>
        ) : null
      }
      shown={selection.choosing ? undefined : shown}
      chosen={chosen}
      actions={selection.choosing ? selectionActions : menu}
      onPress={(event) => {
        if (!selection.takesPress(event, [id])) openEntry(id);
      }}
    />
  );
}
