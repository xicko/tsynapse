import { useQuery } from '@tanstack/react-query';
import { ApiError } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';

import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from '../keys';

const lookEvery = 3_000;
const askAgainEvery = 60_000;

export const shownMinutes = 60;

export function isTooOld(error: unknown): boolean {
  return error instanceof ApiError && error.status === 409;
}

export function isHidden(error: unknown): boolean {
  return isMissing(error) || (error instanceof ApiError && error.status === 403);
}

function useLooks(): boolean {
  const isVisible = useAppVisible();
  return useIsFocused() && isVisible;
}

export function useVitals(deviceId: string, isMeasured = true) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.vitals(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/vitals', { params: { path: { deviceId } }, signal })),
    enabled: useLooks() && isMeasured,
    refetchInterval: ({ state: { error } }) =>
      isHidden(error) || isTooOld(error) ? askAgainEvery : lookEvery,
    retry: false,
  });
}

export function useVitalHistory(deviceId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.vitalHistory(deviceId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/devices/{deviceId}/vital-history', {
          params: { path: { deviceId }, query: { minutes: shownMinutes } },
          signal,
        }),
      ),
    enabled: useLooks(),
    refetchInterval: askAgainEvery,
    retry: false,
  });
}
