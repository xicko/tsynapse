import { t } from '@lingui/core/macro';
import type { Device, Node } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { useSettled } from '@/components/use-settled';
import { useReach } from '@/events/use-reach';
import { newId } from '@/features/files/transfers/transfer';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import type { TerminalSize } from './connection/terminal-connection';
import { placeOf as folderPlace, useFolderStore } from './folder-store';
import {
  canOpenHere,
  closeHere,
  isOpenHere,
  openHere,
  useTerminalsHere,
  type OnThisPhone,
  type OpenTerminal,
} from './here/shells-here';
import { terminalKeys } from './keys';
import { rememberComputer } from './last-computer';
import { useLiveArgumentsStore } from './live-arguments';
import { askForShell } from './new-shell';
import { terminalListOptions } from './terminal-lists';
import { withTerminal } from './with-terminal';

const listLastsFor = 15_000;

type OnTmux = {
  readonly sessionId: string;
  readonly windowId?: string | undefined;
  readonly fits?: boolean | undefined;
};
export type OnComputer = {
  readonly nodeId: Node['id'];
  readonly directory?: string;
  readonly typed?: string;
  readonly tmux?: OnTmux;
};
export type OnPhone = { readonly deviceId: Device['id']; readonly words: readonly string[] };
export type Place = OnComputer | OnPhone | OnThisPhone;
export type NewTerminal = TerminalSize & Place;

const isShell = (words: readonly string[]) => words.length === 1 && words[0] === 'shell';
const isNewShell = (wanted: OnComputer | OnPhone) => 'nodeId' in wanted && !wanted.tmux;

function placeOf(wanted: OnComputer | OnPhone) {
  if ('nodeId' in wanted) {
    const { nodeId, directory, typed, tmux } = wanted;
    return {
      nodeId,
      ...(directory ? { directory } : {}),
      ...(typed ? { typed } : {}),
      ...(tmux ? { tmux } : {}),
    };
  }
  const { deviceId, words } = wanted;
  return { deviceId, ...(isShell(words) ? {} : { arguments: words }) };
}

export function useTerminals(watched: boolean) {
  const { api } = useHub();
  return useQuery({
    ...terminalListOptions(api),
    select: ({ items }) => items,
    refetchInterval: watched && listLastsFor,
  });
}

export function useAllTerminals(watched: boolean) {
  const here = useTerminalsHere();
  const query = useTerminals(watched);
  const { data, error, isPaused, isLoading } = query;
  const { errorUpdateCount, dataUpdatedAt, refetch } = query;
  const [standsAlone, setStandsAlone] = useState(false);
  const isAway = useReach() !== 'ok' || error !== null || isPaused;
  const isMissing = data === undefined && canOpenHere();
  if (isMissing && isAway && !standsAlone) setStandsAlone(true);
  const showsOnlyHere = isMissing && standsAlone;
  return {
    errorUpdateCount,
    dataUpdatedAt,
    isLoading,
    refetch,
    data: data || showsOnlyHere ? [...(data ?? []), ...here] : undefined,
    error: showsOnlyHere ? null : error,
  };
}

export function useRefreshTerminals(): () => void {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: terminalKeys.list });
}

export function useTerminalExists({ id, here }: OpenTerminal): () => Promise<boolean> {
  const { api, queryClient } = useHub();
  return async () => {
    if (here) return isOpenHere(id);
    const options = { ...terminalListOptions(api), staleTime: 0, retry: false };
    const { items } = await queryClient.query(options);
    return items.some((terminal) => terminal.id === id);
  };
}

export function useFolderCompletion(nodeId: Node['id'] | undefined, typed: string) {
  const { api } = useHub();
  const prefix = useSettled(typed.trimStart());
  return useQuery({
    queryKey: terminalKeys.folders(nodeId ?? '', prefix),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/terminal-folders', {
          params: { query: { nodeId: nodeId ?? '', prefix } },
          signal,
        }),
      ),
    enabled: nodeId !== undefined,
    placeholderData: (earlier) => earlier,
    select: ({ items }) => items,
    retry: false,
  });
}

export function useOpenTerminal() {
  const { api, hubUrl } = useHub();
  const queryClient = useQueryClient();
  const remember = useLiveArgumentsStore((state) => state.remember);
  const rememberFolder = useFolderStore((state) => state.remember);
  return useSingleMutation({
    mutationKey: terminalKeys.open,
    mutationFn: ({ columns, rows, ...wanted }: NewTerminal): Promise<OpenTerminal> => {
      if ('here' in wanted) return openHere(wanted, columns, rows);
      const body = { ...placeOf(wanted), columns, rows };
      const header = { 'Idempotency-Key': newId('request') };
      const ask = (wish = {}) =>
        unwrap(api.POST('/terminals', { params: { header }, body: { ...body, ...wish } }));
      return isNewShell(wanted) ? askForShell(ask) : ask();
    },
    onSuccess: async (opened, wanted) => {
      if ('here' in wanted) return;
      if ('words' in wanted) remember(opened.id, wanted.words);
      else {
        const { nodeId, directory } = wanted;
        rememberComputer(nodeId);
        if (directory) rememberFolder(folderPlace(hubUrl, nodeId), directory);
      }
      const { queryKey } = terminalListOptions(api);
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, (list) => withTerminal(list, opened));
    },
    onError: async (_, wanted) => {
      if ('here' in wanted) return;
      await queryClient.invalidateQueries({ queryKey: terminalKeys.list });
    },
  });
}

export function useJoinTerminal(terminalId: string) {
  const { api } = useHub();
  return useSingleMutation({
    mutationKey: [...terminalKeys.join, terminalId],
    mutationFn: () =>
      api.POST('/terminals/{terminalId}/joins', { params: { path: { terminalId } } }),
    onError: (error) => showFailure(t`Could not open the terminal`, error),
  });
}

export function useCloseTerminal({ id: terminalId, here }: Pick<OpenTerminal, 'id' | 'here'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: [...terminalKeys.close, terminalId],
    mutationFn: async () => {
      if (here) await closeHere(terminalId);
      else {
        const params = { path: { terminalId } };
        await ignoreMissing(api.DELETE('/terminals/{terminalId}', { params }));
      }
    },
    onSettled: async () => {
      if (!here) await queryClient.invalidateQueries({ queryKey: terminalKeys.list });
    },
  });
}
