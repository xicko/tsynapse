import type { File as HubFile } from '@tsynapse/api';
import { Row } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { shortTime, timeAgo } from '@/time/format-time';

import { FileBadge } from './file-badge';
import { deliveryOf, expiresSoon, expiryOf, formatBytes, timeLeftOf } from './file-facts';
import { useDeviceName } from './files-queries';

type FileListRowProps = {
  readonly file: HubFile;
  readonly now: number;
};

export function FileListRow({ file, now }: FileListRowProps) {
  const { id, name, mediaType, sizeBytes, createdAt } = file;
  const from = useDeviceName(file.deviceId);
  const delivery = deliveryOf(file, useDeviceName(file.recipientId));
  const size = formatBytes(sizeBytes);
  const left = timeLeftOf(file, now);
  const facts = [size, from, timeAgo(createdAt, now), delivery, expiryOf(file, now)];
  return (
    <Row
      title={name}
      titleLines={1}
      detail={[size, from, shortTime(createdAt, now), delivery].filter(Boolean).join(' · ')}
      label={[name, ...facts].filter(Boolean).join(', ')}
      leading={<FileBadge name={name} mediaType={mediaType} />}
      trailing={
        left ? (
          <Text fontSize="$2" color={expiresSoon(file, now) ? '$warningText' : '$textMuted'}>
            {left}
          </Text>
        ) : null
      }
      onPress={() => void SheetManager.show('file-sheet', { payload: { fileId: id } })}
    />
  );
}
