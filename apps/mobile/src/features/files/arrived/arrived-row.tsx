import { Row } from '@tsynapse/ui';

import { shortTime, timeAgo } from '@/time/format-time';

import { FileBadge } from '../file-badge';
import { formatBytes } from '../file-facts';
import type { Arrived } from './open-kept';
import { useArrivedActions } from './use-arrived-actions';

type ArrivedRowProps = { readonly arrived: Arrived; readonly now: number };

export function ArrivedRow({ arrived, now }: ArrivedRowProps) {
  const { openFirst, menuOf } = useArrivedActions();
  const { name, mediaType, sizeBytes, startedAt, savedIn } = arrived.record;
  const arrivedAt = new Date(startedAt).toISOString();
  const size = formatBytes(sizeBytes);
  return (
    <Row
      title={name}
      titleLines={1}
      detail={[size, shortTime(arrivedAt, now), savedIn].filter(Boolean).join(' · ')}
      label={[name, size, timeAgo(arrivedAt, now), savedIn].filter(Boolean).join(', ')}
      leading={<FileBadge name={name} mediaType={mediaType} />}
      trailing={null}
      actions={menuOf(arrived)}
      onPress={() => openFirst(arrived)}
    />
  );
}
