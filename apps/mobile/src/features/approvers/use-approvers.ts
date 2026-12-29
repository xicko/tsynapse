import { ApiError } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useAwaited } from '@/queries/awaited-parts';

import { approverKeys } from './keys';

const needsPhone = 'urn:tsynapse:needs-phone';

export function useApprovers() {
  const { api } = useHub();
  const { data, isLoading } = useQuery({
    queryKey: approverKeys.all,
    queryFn: ({ signal }) => unwrap(api.GET('/approvers', { signal })),
  });
  useAwaited(isLoading);
  return data;
}

export function useNeedsPhone() {
  const approvers = useApprovers();
  return approvers?.mayApprove === false ? approvers : undefined;
}

export const asksPhone = (error: unknown): boolean =>
  error instanceof ApiError && error.problem?.type === needsPhone;
