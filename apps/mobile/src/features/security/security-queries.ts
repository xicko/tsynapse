import { t } from '@lingui/core/macro';
import type { Node, SecurityKind, SecurityWatcher } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQuery } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { securityKeys } from './keys';

const pageSize = 50;

type KindChange = Pick<SecurityKind, 'kind' | 'label' | 'choice'>;

export function useSecurityEvents() {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions({
      queryKey: securityKeys.events,
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/security-events', { params: { query: { limit: pageSize, cursor } }, signal }),
        ),
    }),
  );
}

export function useAuditLog() {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions({
      queryKey: securityKeys.actions,
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/audit-entries', { params: { query: { limit: pageSize, cursor } }, signal }),
        ),
    }),
  );
}

export function useSecurityKinds() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: securityKeys.kinds,
    queryFn: ({ signal }) => unwrap(api.GET('/security-kinds', { signal })),
  });
  const changes = usePendingChanges<KindChange>(securityKeys.choose);
  const unsaved = new Map(changes.map(({ values }) => [values.kind, values.choice]));
  return {
    query,
    kinds: query.data?.items.map((kind) => ({
      ...kind,
      choice: unsaved.get(kind.kind) ?? kind.choice,
    })),
    unsaved,
    waits: changes.some(({ waits }) => waits),
  };
}

export const missesLogins = (
  { deviceId, logins, failedLogins }: SecurityWatcher,
  get: (nodeId: string) => Node | undefined,
): boolean => logins && !failedLogins && get(deviceId)?.os === 'linux';

export function useSecurityWatchers() {
  const { api } = useHub();
  return useQuery({
    queryKey: securityKeys.watchers,
    queryFn: ({ signal }) => unwrap(api.GET('/security-watchers', { signal })),
  });
}

export function securityChoice(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: securityKeys.choose,
    scope: { id: 'security-kinds' },
    mutationFn: ({ kind, choice }: KindChange) =>
      unwrap(api.PATCH('/security-kinds/{kind}', { params: { path: { kind } }, body: { choice } })),
    onError: (error, { label }) => showFailure(t`“${label}” was not changed`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: securityKeys.kinds }),
  });
}

export function useChooseSecurity() {
  return useMutation(securityChoice(useHub())).mutate;
}
