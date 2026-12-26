import { useQuery, useQueryClient } from '@tanstack/react-query';
import type { PhoneClipboard } from 'tsynapse-native';

const trustedAppsKey = ['trusted-apps'];

export function useTrustedApps(clipboard: PhoneClipboard) {
  const queryClient = useQueryClient();
  const { data: apps = [] } = useQuery({
    queryKey: trustedAppsKey,
    queryFn: () => clipboard.trustedApps(),
    networkMode: 'always',
    staleTime: 0,
    refetchOnWindowFocus: 'always',
  });
  const forget = (packageName: string) => {
    clipboard.forgetApp(packageName);
    void queryClient.invalidateQueries({ queryKey: trustedAppsKey });
  };
  return { apps, forget };
}
