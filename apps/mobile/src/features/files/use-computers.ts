import { useNodes } from '@/features/nodes/nodes-queries';
import { useThisDevice } from '@/features/settings/use-this-device';

export type Computer = {
  readonly id: string;
  readonly name: string;
  readonly connected: boolean;
};

export function useComputers(): readonly Computer[] {
  const { data: nodes = [] } = useNodes();
  const { data: device } = useThisDevice();
  if (!device) return [];
  return nodes
    .filter(({ id, capabilities }) => id !== device.deviceId && capabilities.includes('files'))
    .map(({ id, displayName, connected }) => ({ id, name: displayName, connected }));
}
