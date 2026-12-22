import type { WithheldCapability } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from './keys';

export function useWithheld(): readonly WithheldCapability[] {
  const { api } = useHub();
  const { data: nodes = [] } = useNodes();
  const { data: device } = useQuery({
    queryKey: settingsKeys.thisDevice,
    queryFn: ({ signal }) => unwrap(api.GET('/me', { signal })),
  });
  const thisNode = nodes.find(({ id }) => id === device?.deviceId);
  return thisNode?.withheldCapabilities ?? [];
}
