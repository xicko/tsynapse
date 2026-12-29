import { t } from '@lingui/core/macro';

import { useComputers } from '@/features/agents/use-computers';
import { useDevices } from '@/features/devices/devices-queries';

import type { OpenTerminal } from './here/shells-here';
import type { Place } from './terminals-queries';

type Somewhere = Pick<OpenTerminal, 'nodeId' | 'deviceId' | 'here'> | Place;

export function usePlaceName(): (place: Somewhere) => string {
  const computers = useComputers();
  const { data: devices, isPending } = useDevices();
  return (place) => {
    if ('here' in place && place.here) {
      return place.here === 'root' ? t`This phone (root)` : t`This phone`;
    }
    if (!('deviceId' in place) || !place.deviceId) {
      return 'nodeId' in place ? computers.nameOf(place.nodeId) : '';
    }
    const phone = devices?.find(({ id }) => id === place.deviceId);
    return phone?.displayName ?? (isPending ? '…' : t`Unknown phone`);
  };
}
