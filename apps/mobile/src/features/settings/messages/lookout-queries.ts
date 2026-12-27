import { t } from '@lingui/core/macro';
import type { Lookout } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { settingsKeys } from '../keys';

export type LookoutChange = Pick<Lookout, 'enabled' | 'chosenId'>;

export function useLookout() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: settingsKeys.lookout,
    queryFn: ({ signal }) => unwrap(api.GET('/lookout', { signal })),
  });
  useTellMissing(query, t`which computer watches`);
  return query;
}

export function useChangeLookout() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: settingsKeys.changeLookout,
    mutationFn: async (change: LookoutChange) => {
      await api.PUT('/lookout', { body: change });
    },
    onError: (error) => showFailure(t`Not saved`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: settingsKeys.lookout }),
  });
}
