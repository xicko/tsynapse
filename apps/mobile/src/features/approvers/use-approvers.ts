import { ApiError } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { needsPhone } from '@/hub/phone-consent';
import { unwrap } from '@/hub/unwrap';

import { approverKeys } from './keys';

export function useApprovers() {
  const { api } = useHub();
  return useQuery({
    queryKey: approverKeys.all,
    queryFn: ({ signal }) => unwrap(api.GET('/approvers', { signal })),
  }).data;
}

export function useNeedsPhone() {
  const approvers = useApprovers();
  return approvers?.mayApprove === false ? approvers : undefined;
}

export const asksPhone = (error: unknown): boolean =>
  error instanceof ApiError && error.problem?.type === needsPhone;
