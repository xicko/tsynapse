import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';

import { useIsSlow } from '@/components/sending-line';
import { clockTime } from '@/time/format-time';

import { useMockLocationNote } from './mock-location-queries';

type MockLocationRowProps = { readonly deviceId: Device['id']; readonly now: number };

export function MockLocationRow({ deviceId, now }: MockLocationRowProps) {
  const note = useMockLocationNote(deviceId);
  const isUnsure = useIsSlow(note?.isConfirmed === false);
  const until = note && clockTime(isUnsure ? note.mayLastUntil : note.endsAt, now);
  return (
    <Row
      title={t`Mock location`}
      detail={until && (isUnsure ? t`May be on until ${until}` : t`On until ${until}`)}
      icon="place"
      onPress={() =>
        router.push({ pathname: '/devices/location/[deviceId]', params: { deviceId } })
      }
    />
  );
}
