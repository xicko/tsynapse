import type { File as HubFile } from '@tsynapse/api';
import { ChosenMark, Row, type MenuItem } from '@tsynapse/ui';
import { Text } from 'tamagui';

import type { Selection } from '@/selection/use-selection';
import { shortTime, timeAgo } from '@/time/format-time';

import { badgeSize, FileBadge } from './file-badge';
import { deliveryOf, expiresSoon, expiryOf, formatBytes, timeLeftOf } from './file-facts';
import { useDeviceName } from './files-queries';
import { openFile, useFileMenu } from './use-file-menu';

type FileListRowProps = {
  readonly file: HubFile;
  readonly now: number;
  readonly shown: boolean | undefined;
  readonly selection: Selection;
  readonly selectionActions: readonly MenuItem[];
};

export function FileListRow({ file, now, shown, selection, selectionActions }: FileListRowProps) {
  const { id, name, mediaType, sizeBytes, createdAt } = file;
  const from = useDeviceName(file.deviceId);
  const delivery = deliveryOf(file, useDeviceName(file.recipientId));
  const size = formatBytes(sizeBytes);
  const left = timeLeftOf(file, now);
  const chosen = selection.isChosen([id]);
  const menu = useFileMenu(file, () => selection.choose([id]), shown);
  const facts = [size, from, timeAgo(createdAt, now), delivery, expiryOf(file, now)];
  return (
    <Row
      title={name}
      titleLines={1}
      detail={[size, from, shortTime(createdAt, now), delivery].filter(Boolean).join(' · ')}
      label={[name, ...facts].filter(Boolean).join(', ')}
      leading={
        chosen ? <ChosenMark size={badgeSize} /> : <FileBadge name={name} mediaType={mediaType} />
      }
      trailing={
        left ? (
          <Text fontSize="$2" color={expiresSoon(file, now) ? '$warningText' : '$textMuted'}>
            {left}
          </Text>
        ) : null
      }
      shown={selection.choosing ? undefined : shown}
      chosen={chosen}
      actions={selection.choosing ? selectionActions : menu}
      onPress={(event) => {
        if (!selection.takesPress(event, [id])) openFile(file);
      }}
    />
  );
}
