import { useDevices } from '@/features/devices/devices-queries';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useThisDevice } from '@/features/settings/use-this-device';

import type { Recipient } from './transfers/transfer';

export type FileTarget = Recipient & { readonly connected: boolean };

type Recipients = { readonly targets: readonly FileTarget[]; readonly complete: boolean };

export function useKnownRecipients(): Recipients {
  const { data: nodes } = useNodes();
  const { data: devices } = useDevices();
  const { data: device } = useThisDevice();
  if (!device) return { targets: [], complete: false };
  const computers = (nodes ?? [])
    .filter(({ capabilities }) => capabilities.includes('files'))
    .map(({ id, displayName, connected }) => ({ id, name: displayName, connected }));
  const known = new Set(nodes?.map(({ id }) => id));
  const phones = (devices ?? [])
    .filter(({ id, facts }) => facts?.receivesFiles === true && !known.has(id))
    .map(({ id, displayName, online }) => ({
      id,
      name: displayName,
      connected: online,
      way: 'hub' as const,
    }));
  const targets = [...computers, ...phones].filter(({ id }) => id !== device.deviceId);
  return { targets, complete: nodes !== undefined && devices !== undefined };
}

export function useRecipients(): readonly FileTarget[] {
  return useKnownRecipients().targets;
}
