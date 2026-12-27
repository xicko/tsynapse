import { useDevices } from '@/features/devices/devices-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useThisDevice } from '@/features/settings/use-this-device';

import type { Recipient } from './transfers/transfer';

export type FileTarget = Recipient & { readonly connected: boolean };

type Recipients = {
  readonly targets: readonly FileTarget[];
  readonly complete: boolean;
  readonly failed: boolean;
};

export function useKnownRecipients(): Recipients {
  const { data: nodes, isError: noNodes } = useNodes();
  const { data: devices, isError: noDevices } = useDevices();
  const { data: device, isError: notMe } = useThisDevice();
  const failed = noNodes || noDevices || notMe;
  if (!device) return { targets: [], complete: false, failed };
  const computers = (nodes ?? [])
    .filter(({ capabilities }) => capabilities.includes('files'))
    .map(({ id, displayName, connected }) => ({ id, name: displayName, connected }));
  const known = new Set(nodes?.map(({ id }) => id));
  const phones = (devices ?? [])
    .filter(({ id, facts }) => facts?.receivesFiles === true && !known.has(id))
    .map(({ id, displayName, online, facts }) => ({
      id,
      name: displayName,
      connected: online,
      way: 'hub' as const,
      fetchesStraight: facts?.fetchesStraight === true,
    }));
  const targets = [...computers, ...phones].filter(({ id }) => id !== device.deviceId);
  return { targets, complete: nodes !== undefined && devices !== undefined, failed };
}

export function useRecipients(): readonly FileTarget[] {
  return useKnownRecipients().targets;
}
