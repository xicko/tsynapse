import type { Device, Node, TerminalList } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useSettled } from '@/components/use-settled';
import { newId } from '@/features/files/transfers/transfer';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import type { TerminalSize } from './connection/terminal-connection';
import { placeOf as folderPlace, useFolderStore } from './folder-store';
import { terminalKeys } from './keys';
import { useLiveArgumentsStore } from './live-arguments';
import { askForShell } from './new-shell';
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
export type NewTerminal = TerminalSize & (OnComputer | OnPhone);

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

function useListOptions() {
  const { api } = useHub();
  return {
    queryKey: terminalKeys.list,
    queryFn: ({ signal }: { signal: AbortSignal }) => unwrap(api.GET('/terminals', { signal })),
  };
}

export function useTerminals(watched: boolean) {
  return useQuery({
    ...useListOptions(),
    select: ({ items }) => items,
    refetchInterval: watched && listLastsFor,
  });
}

export function useRefreshTerminals(): () => void {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: terminalKeys.list });
}

export function useTerminalExists(terminalId: string): () => Promise<boolean> {
  const { queryClient } = useHub();
  const options = useListOptions();
  return async () => {
    const { items } = await queryClient.query({ ...options, staleTime: 0, retry: false });
    return items.some(({ id }) => id === terminalId);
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
    mutationFn: ({ columns, rows, ...wanted }: NewTerminal) => {
      const body = { ...placeOf(wanted), columns, rows };
      const header = { 'Idempotency-Key': newId('request') };
      const ask = (wish = {}) =>
        unwrap(api.POST('/terminals', { params: { header }, body: { ...body, ...wish } }));
      return isNewShell(wanted) ? askForShell(ask) : ask();
    },
    onSuccess: async (opened, wanted) => {
      if ('words' in wanted) remember(opened.id, wanted.words);
      else if (wanted.directory) {
        rememberFolder(folderPlace(hubUrl, wanted.nodeId), wanted.directory);
      }
      await queryClient.cancelQueries({ queryKey: terminalKeys.list });
      queryClient.setQueryData<TerminalList>(terminalKeys.list, (list) =>
        withTerminal(list, opened),
      );
    },
    onError: () => queryClient.invalidateQueries({ queryKey: terminalKeys.list }),
  });
}

export function useCloseTerminal(terminalId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: [...terminalKeys.close, terminalId],
    mutationFn: () =>
      ignoreMissing(api.DELETE('/terminals/{terminalId}', { params: { path: { terminalId } } })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: terminalKeys.list }),
  });
}
