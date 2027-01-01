import { t } from '@lingui/core/macro';
import type { AppTrial } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { hubStatusKeys } from './keys';

export function useAppTrial(enabled = true) {
  const { api } = useHub();
  return useQuery({
    queryKey: hubStatusKeys.appTrial,
    queryFn: async ({ signal }): Promise<AppTrial | null> => {
      try {
        return await unwrap(api.GET('/app-trial', { signal }));
      } catch (error) {
        if (isMissing(error)) return null;
        throw error;
      }
    },
    enabled,
  });
}

export function useGiveApp() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (versionCode: number) =>
      unwrap(api.PUT('/app-trial/given', { body: { versionCode } })),
    onSuccess: () =>
      showToast({
        title: t`All phones get the new app`,
        message: t`Each one within the hour, when nobody uses it.`,
      }),
    onError: (error) => showFailure(t`The new app still waits`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: hubStatusKeys.appTrial }),
  });
}
