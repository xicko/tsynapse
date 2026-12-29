import type { Api, Consent } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { usePollingWithoutEvents } from '@/features/agents/polling';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { consentKeys } from './keys';

const lookAgain = 10_000;

export function useWaitingConsents() {
  const { api } = useHub();
  return useQuery({
    queryKey: consentKeys.waiting,
    queryFn: ({ signal }) => unwrap(api.GET('/consents', { signal })),
    refetchInterval: usePollingWithoutEvents(lookAgain),
  });
}

const consentOptions = (api: Api, consentId: string) =>
  queryOptions({
    queryKey: consentKeys.one(consentId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/consents/{consentId}', { params: { path: { consentId } }, signal })),
  });

export function useConsent(consentId: string) {
  const { api } = useHub();
  return useQuery({
    ...consentOptions(api, consentId),
    enabled: use(PageIsShown),
    refetchOnMount: 'always',
    refetchInterval: ({ state }) => (state.data?.state === 'waiting' ? lookAgain : false),
  });
}

export function useDecideConsent(consentId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: consentKeys.decide(consentId),
    mutationFn: (decision: 'allow' | 'deny') =>
      unwrap(
        api.POST('/consents/{consentId}/decision', {
          params: { path: { consentId } },
          body: { decision },
        }),
      ),
    onSuccess: (changed: Consent) =>
      queryClient.setQueryData(consentOptions(api, consentId).queryKey, changed),
    onSettled: () => queryClient.invalidateQueries({ queryKey: consentKeys.all }),
  });
}
