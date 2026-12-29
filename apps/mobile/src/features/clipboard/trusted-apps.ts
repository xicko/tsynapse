import { t } from '@lingui/core/macro';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { PhoneClipboard } from 'tsynapse-native';

import { useItemsOf } from '@/queries/items-of';

const trustedAppsKey = ['trusted-apps'];

export function useTrustedApps(clipboard: PhoneClipboard) {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: trustedAppsKey,
    queryFn: () => clipboard.trustedApps(),
    networkMode: 'always',
    staleTime: 0,
    refetchOnWindowFocus: 'always',
  });
  const apps = useItemsOf(query, t`apps that send without asking`);
  const forget = (packageName: string) => {
    clipboard.forgetApp(packageName);
    void queryClient.invalidateQueries({ queryKey: trustedAppsKey });
  };
  return { apps, forget };
}
