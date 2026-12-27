import type { Device, Note } from '@tsynapse/api';

import { isMissing } from '@/hub/is-missing';
import { useTellMissing } from '@/queries/missing-parts';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useReadThrough } from '@/reading/read-mark';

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
};

export function useChatPlaces() {
  const { devices, current, nameOf } = useTailnetDevices();
  const chats = useChats();
  const newest = useNewestNote().data;
  useTellMissing(chats, 'chats with one device');

  const everyone: ChatPlace = {
    id: everyoneId,
    name: 'Everyone',
    latest: newest,
    takesMessages: true,
  };
  const deviceWith = (wanted: string) => devices.find(({ id }) => id === wanted);
  const places = [
    everyone,
    ...(chats.data ?? []).map(({ deviceId, deviceName, latest, takesMessages }): ChatPlace => {
      const device = deviceWith(deviceId);
      const name = device?.displayName ?? firstLabel(deviceName);
      return { id: deviceId, deviceId, name, device, latest, takesMessages };
    }),
  ];
  const placeOf = (wanted: string | undefined): ChatPlace => {
    const known = places.find(({ id }) => id === wanted);
    if (known) return known;
    if (!wanted || wanted === current?.id || isMissing(chats.error)) return everyone;
    return {
      id: wanted,
      deviceId: wanted,
      name: nameOf(wanted) ?? 'This device',
      device: deviceWith(wanted),
      takesMessages: chats.data === undefined,
    };
  };
  return { places, placeOf, devices, ownId: current?.id };
}

export function useIsNew({ deviceId, latest }: ChatPlace, ownId: string | undefined): boolean {
  const through = useReadThrough('note', deviceId);
  if (!latest || ownId === undefined || latest.deviceId === ownId) return false;
  return latest.id > through;
}
