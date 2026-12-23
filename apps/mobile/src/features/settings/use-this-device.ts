import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { settingsKeys } from './keys';

export function useThisDevice() {
  const { api } = useHub();
  return useQuery({
    queryKey: settingsKeys.thisDevice,
    queryFn: ({ signal }) => unwrap(api.GET('/me', { signal })),
  });
}
