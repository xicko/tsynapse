import { t } from '@lingui/core/macro';
import type { Device, Note } from '@tsynapse/api';

import { useTailnetDevices } from '@/features/devices/use-tailnet-devices';
import { isMissing } from '@/hub/is-missing';
import { useTellMissing } from '@/queries/missing-parts';
import { useReadMarks } from '@/reading/read-mark';

import { firstLabel } from './first-label';
import { useChats, useNewestNote } from './notes-queries';

const everyoneId = 'everyone';

export type ChatPlace = {
  readonly id: string;
  readonly deviceId?: string;
  readonly name: string;
  readonly device?: Device | undefined;
  readonly latest?: Note | undefined;
  readonly takesMessages: boolean;
  readonly isNew: boolean;
  readonly needsNewerHub?: boolean;
};

type KnownPlace = Omit<ChatPlace, 'isNew'>;

function isFromOther({ deviceId, latest }: KnownPlace, ownId: string | undefined): boolean {
  if (!latest) return false;
  if (deviceId !== undefined) return latest.deviceId === deviceId;
  return ownId !== undefined && latest.deviceId !== ownId;
}

export function useChatPlaces() {
  const { devices, current, nameOf, isLoading: awaitsItself } = useTailnetDevices();
  const chats = useChats();
  const newest = useNewestNote();
  useTellMissing(chats, t`chats with one device`);

  const everyone: KnownPlace = {
    id: everyoneId,
    name: t`Everyone`,
    latest: newest.data,
    takesMessages: true,
  };
  const deviceWith = (wanted: string) => devices.find(({ id }) => id === wanted);
  const known = [
    everyone,
    ...(chats.data ?? []).map(({ deviceId, deviceName, latest, takesMessages }): KnownPlace => {
      const device = deviceWith(deviceId);
      const name = device?.displayName ?? firstLabel(deviceName);
      return { id: deviceId, deviceId, name, device, latest, takesMessages };
    }),
  ];
  const marks = useReadMarks(
    'note',
    known.map(({ deviceId }) => deviceId),
  );
  const places = known.map((place, index): ChatPlace => {
    const isAfterMark = (place.latest?.id ?? '') > (marks[index] ?? '');
    return { ...place, isNew: isAfterMark && isFromOther(place, current?.id) };
  });
  const placeOf = (wanted: string | undefined): ChatPlace | undefined => {
    const [toEveryone = { ...everyone, isNew: false }] = places;
    const found = places.find(({ id }) => id === wanted);
    if (found) return found;
    if (!wanted) return toEveryone;
    if (wanted === current?.id) return undefined;
    return {
      id: wanted,
      deviceId: wanted,
      name: nameOf(wanted) ?? t`This device`,
      device: deviceWith(wanted),
      takesMessages: chats.data === undefined,
      isNew: false,
      needsNewerHub: isMissing(chats.error),
    };
  };
  const isFirstLoad = [chats, newest].some(({ isLoading, isFetched }) => isLoading && !isFetched);
  return { places, placeOf, devices, ownId: current?.id, awaitsItself, isFirstLoad };
}
