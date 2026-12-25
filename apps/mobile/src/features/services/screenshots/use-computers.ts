import { useDevices } from '@/features/devices/devices-queries';
import { useNodes } from '@/features/nodes/nodes-queries';

export type Computer = { readonly id: string; readonly name: string };

export function useComputersForFiles(): readonly Computer[] | undefined {
  const { data: nodes } = useNodes();
  const { data: devices } = useDevices();
  if (!nodes || !devices) return undefined;
  const alwaysOn = devices.find(({ hostsHub }) => hostsHub)?.id;
  const rank = ({ id, connected }: (typeof nodes)[number]) =>
    id === alwaysOn ? 0 : connected ? 1 : 2;
  return nodes
    .filter(({ capabilities }) => capabilities.includes('files'))
    .sort((one, other) => rank(one) - rank(other))
    .map(({ id, displayName }) => ({ id, name: displayName }));
}
