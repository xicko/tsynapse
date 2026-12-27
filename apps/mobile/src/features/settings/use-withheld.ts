import type { WithheldCapability } from '@tsynapse/api';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useTellMissing } from '@/queries/missing-parts';

import { useThisDevice } from './use-this-device';

export function useWithheld(): readonly WithheldCapability[] {
  const query = useNodes();
  useTellMissing(query, 'what the hub does not use');
  const { data: device } = useThisDevice();
  const thisNode = query.data?.find(({ id }) => id === device?.deviceId);
  return thisNode?.withheldCapabilities ?? [];
}
