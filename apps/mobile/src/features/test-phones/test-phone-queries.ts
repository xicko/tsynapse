import { t } from '@lingui/core/macro';
import type { AgentSession, PhoneUse, TestPhone } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { usePollingWithoutEvents } from '@/features/agents/polling';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { testPhoneKeys } from './keys';

const listInterval = 15_000;

export function useTestPhones() {
  const { api } = useHub();
  const interval = usePollingWithoutEvents(listInterval);
  const query = useQuery({
    queryKey: testPhoneKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/test-phones', { signal })),
    enabled: use(PageIsShown),
    refetchInterval: ({ state }) => (isMissing(state.error) ? false : interval),
  });
  useTellMissing(query, t`phones for tests`);
  return query;
}

export function useTestPhone(deviceId: string): TestPhone | undefined {
  return useTestPhones().data?.items.find((phone) => phone.deviceId === deviceId);
}

export function usePhoneOf(session: AgentSession): TestPhone | undefined {
  return useTestPhones().data?.items.find(({ use }) => use?.sessionId === session.id);
}

export function useSimulatedPhoneOf(session: AgentSession): PhoneUse | undefined {
  return useTestPhones().data?.simulated?.find(({ sessionId }) => sessionId === session.id);
}

export function useAllowTestPhone(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const path = { params: { path: { deviceId } } };
  return useSingleMutation({
    mutationKey: testPhoneKeys.allow(deviceId),
    mutationFn: async (allowed: boolean) => {
      if (allowed) await api.PUT('/test-phones/{deviceId}', path);
      else await ignoreMissing(api.DELETE('/test-phones/{deviceId}', path));
    },
    onError: (error, allowed) => showFailure(allowed ? t`Not allowed` : t`Not taken back`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: testPhoneKeys.list }),
  });
}

export function useTakeBackTestPhone(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: testPhoneKeys.takeBack(deviceId),
    mutationFn: async () => {
      await ignoreMissing(
        api.DELETE('/test-phones/{deviceId}/use', { params: { path: { deviceId } } }),
      );
    },
    onSuccess: () =>
      showToast({ title: t`Phone taken back`, message: t`No agent gets it for 10 minutes.` }),
    onError: (error) => showFailure(t`Not taken back`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: testPhoneKeys.list }),
  });
}

export function useStopSimulatedPhone(sessionId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: testPhoneKeys.stopSimulated(sessionId),
    mutationFn: async () => {
      await ignoreMissing(
        api.DELETE('/simulated-phones/{sessionId}', { params: { path: { sessionId } } }),
      );
    },
    onSuccess: () =>
      showToast({
        title: t`Simulated phone ended`,
        message: t`The agent gets no phone until you write to it.`,
      }),
    onError: (error) => showFailure(t`Not ended`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: testPhoneKeys.list }),
  });
}
