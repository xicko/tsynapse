import type { Device, Presence } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { sinceTime } from '@/time/format-time';

import { isComputer } from './device-facts';
import { deviceKeys } from './keys';

type Carriable = Pick<Device, 'id' | 'displayName' | 'os' | 'ownerLogin' | 'current'>;

export const stateNames: Record<Presence['state'], string> = {
  home: 'At home',
  away: 'Away',
  unknown: 'Home or away?',
};

export function phonesOf<Known extends Carriable>(devices: readonly Known[]): readonly Known[] {
  const own = devices.find(({ current }) => current);
  return devices.filter(
    (device) =>
      device.os !== '' &&
      device.os.toLowerCase() !== 'tvos' &&
      !isComputer(device) &&
      (!own?.ownerLogin || device.ownerLogin === own.ownerLogin),
  );
}

export function presenceSentence(
  { state, since }: Pick<Presence, 'state' | 'since'>,
  phone: string | undefined,
  now: number,
): string {
  if (!phone)
    return 'tsynapse will know once one of your phones has left home. Or choose your phone here.';
  const time = since && sinceTime(since, now);
  switch (state) {
    case 'home':
      return time ? `${phone} has been at home since ${time}.` : `${phone} is at home.`;
    case 'away':
      return time ? `${phone} has been away since ${time}.` : `${phone} is away.`;
    case 'unknown':
      return `tsynapse ${time ? `has not known where ${phone} is since ${time}` : `does not know where ${phone} is`}. It may be offline, or the internet at home failed.`;
  }
}

export function usePresence() {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.presence,
    queryFn: ({ signal }): Promise<Presence> => unwrap(api.GET('/presence', { signal })),
  });
}

export function useCarry() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (deviceId: string) => unwrap(api.PATCH('/presence', { body: { deviceId } })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: deviceKeys.presence }),
  });
}
