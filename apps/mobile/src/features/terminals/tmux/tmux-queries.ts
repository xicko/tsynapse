import { t } from '@lingui/core/macro';
import { ApiError, type TmuxSession, type TmuxSessionList } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { terminalKeys } from '../keys';
import { terminalListOptions, tmuxListOptions } from '../terminal-lists';
import { withTerminal } from '../with-terminal';

import { withLastSeen } from './last-seen';

const lookEvery = 15_000;
const wouldResize = 'urn:tsynapse:terminals:would-resize';

export type SeenTmuxSession = TmuxSession & { readonly isSilent: boolean };

const seenIn = ({ items, silentNodeIds = [] }: TmuxSessionList): readonly SeenTmuxSession[] =>
  items.map((session) => ({ ...session, isSilent: silentNodeIds.includes(session.nodeId) }));

export function useTmuxSessions(watched: boolean): readonly SeenTmuxSession[] {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const query = useQuery({
    ...tmuxListOptions,
    queryFn: async ({ signal }) => {
      const answer = await unwrap(api.GET('/tmux-sessions', { signal }));
      return withLastSeen(answer, queryClient.getQueryData(tmuxListOptions.queryKey));
    },
    select: seenIn,
    enabled: watched,
    refetchInterval: ({ state }) => !isMissing(state.error) && lookEvery,
  });
  useTellMissing(query, t`tmux sessions`);
  return query.data ?? [];
}

export const wouldShrink = (error: unknown): boolean =>
  error instanceof ApiError && error.problem?.type === wouldResize;

type TmuxChange = {
  readonly terminalId: string;
  readonly windowId?: string;
  readonly fits?: boolean;
};

export function useChangeTmux() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: terminalKeys.change,
    mutationFn: ({ terminalId, ...tmux }: TmuxChange) =>
      unwrap(
        api.PATCH('/terminals/{terminalId}', { params: { path: { terminalId } }, body: { tmux } }),
      ),
    onSuccess: async (changed) => {
      const { queryKey } = terminalListOptions(api);
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, (list) => withTerminal(list, changed));
    },
  });
}

type Ending = Pick<TmuxSession, 'nodeId' | 'id'>;

export function useEndTmux({ nodeId, id }: Ending) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: [...terminalKeys.endTmux, nodeId, id],
    mutationFn: () =>
      ignoreMissing(
        api.DELETE('/tmux-sessions/{nodeId}/{sessionId}', {
          params: { path: { nodeId, sessionId: id } },
        }),
      ),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: terminalKeys.tmux }),
        queryClient.invalidateQueries({ queryKey: terminalKeys.list }),
      ]),
  });
}
