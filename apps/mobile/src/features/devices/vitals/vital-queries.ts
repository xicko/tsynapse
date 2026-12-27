import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ApiError } from '@tsynapse/api';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { askedFor, stepOf, type Period } from '../history/periods';
import { useLooks } from '../history/use-looks';
import { deviceKeys } from '../keys';

import type { SteppedHistory } from './vital-line';

const lookEvery = 3_000;
const askAgainEvery = 60_000;

export function isTooOld(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409;
}

export function isHidden(error: unknown): boolean {
  return isMissing(error) || (error instanceof ApiError && error.status === 403);
}

export function useVitals(deviceId: string, isConnected: boolean) {
  const { api } = useHub();
  const looks = useLooks();
  return useQuery({
    queryKey: deviceKeys.vitals(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/vitals', { params: { path: { deviceId } }, signal })),
    enabled: looks && isConnected,
    refetchInterval: ({ state: { error } }) =>
      isHidden(error) || isTooOld(error) ? askAgainEvery : lookEvery,
    retry: false,
  });
}

export function useVitalHistory(deviceId: string, period: Period) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.vitalHistory(deviceId, period),
    queryFn: async ({ signal }): Promise<SteppedHistory> => {
      const history = await unwrap(
        api.GET('/devices/{deviceId}/vital-history', {
          params: { path: { deviceId }, query: askedFor(period) },
          signal,
        }),
      );
      return { ...history, step: stepOf(period) };
    },
    enabled: useLooks(),
    refetchInterval: stepOf(period),
    placeholderData: keepPreviousData,
    retry: false,
  });
}
