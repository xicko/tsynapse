import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';

import { useComputers } from '@/features/agents/use-computers';
import { useDevices } from '@/features/devices/devices-queries';

import type { OnComputer, OnPhone } from './terminals-queries';

type Place = Pick<Terminal, 'nodeId' | 'deviceId'> | OnComputer | OnPhone;

export function usePlaceName(): (place: Place) => string {
  const computers = useComputers();
  const { data: devices, isPending } = useDevices();
  return (place) => {
    if (!('deviceId' in place) || !place.deviceId) {
      return 'nodeId' in place ? computers.nameOf(place.nodeId) : '';
    }
    const phone = devices?.find(({ id }) => id === place.deviceId);
    return phone?.displayName ?? (isPending ? '…' : t`Unknown phone`);
  };
}
