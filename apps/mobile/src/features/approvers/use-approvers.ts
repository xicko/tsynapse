import { ApiError } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { isComputer } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { useHub } from '@/hub/hub-session';
import { needsPhone } from '@/hub/phone-consent';
import { unwrap } from '@/hub/unwrap';
import { useAwaited } from '@/queries/awaited-parts';
import { sentence } from '@/sentences/sentence';

import { approverKeys } from './keys';

export function useApproversQuery() {
  const { api } = useHub();
  return useQuery({
    queryKey: approverKeys.all,
    queryFn: ({ signal }) => unwrap(api.GET('/approvers', { signal })),
  });
}

export function useApprovers() {
  const { data, isLoading } = useApproversQuery();
  useAwaited(isLoading);
  return data;
}

export function useNeedsPhone() {
  const approvers = useApprovers();
  return approvers?.mayApprove === false ? approvers : undefined;
}

export function useIsOnComputer(): boolean {
  const own = useDevices().data?.find(({ current }) => current);
  return own === undefined || isComputer(own);
}

export function useTrustRefusal(): string | undefined {
  const refusal = useApprovers()?.trustRefusal;
  return refusal && sentence(refusal);
}

export const asksPhone = (error: unknown): boolean =>
  error instanceof ApiError && error.problem?.type === needsPhone;
