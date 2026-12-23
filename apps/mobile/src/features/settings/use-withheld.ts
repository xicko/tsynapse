import type { WithheldCapability } from '@tsynapse/api';

import { useNodes } from '@/features/nodes/nodes-queries';

import { useThisDevice } from './use-this-device';

export function useWithheld(): readonly WithheldCapability[] {
  const { data: nodes = [] } = useNodes();
  const { data: device } = useThisDevice();
  const thisNode = nodes.find(({ id }) => id === device?.deviceId);
  return thisNode?.withheldCapabilities ?? [];
}
