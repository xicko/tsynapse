import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';

import { settingsKeys } from '@/features/settings/keys';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';

import type { TrustedCapability } from './capabilities';
import { nodeKeys } from './keys';

export function useTrust(nodeId: string, capability: TrustedCapability) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const path = { params: { path: { nodeId, capability } } };
  return useSingleMutation({
    mutationKey: nodeKeys.trust(nodeId, capability),
    mutationFn: async (allowed: boolean) => {
      if (allowed) await api.PUT('/nodes/{nodeId}/trust/{capability}', path);
      else await ignoreMissing(api.DELETE('/nodes/{nodeId}/trust/{capability}', path));
    },
    onError: (error, allowed) => showFailure(allowed ? t`Not allowed` : t`Not taken back`, error),
    onSettled: () =>
      Promise.all(
        [nodeKeys.list, settingsKeys.backups].map((queryKey) =>
          queryClient.invalidateQueries({ queryKey }),
        ),
      ),
  });
}
