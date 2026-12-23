import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

export const releaseKeys = { apps: ['releases', 'apps'] } as const;

export function useReleasedApps(enabled = true) {
  const { api } = useHub();
  return useQuery({
    queryKey: releaseKeys.apps,
    queryFn: ({ signal }) => unwrap(api.GET('/programs', { signal })),
    enabled,
  });
}
