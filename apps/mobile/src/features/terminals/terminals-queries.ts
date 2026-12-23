import type { Node, Terminal, TerminalList } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import type { TerminalSize } from './connection/terminal-connection';
import { terminalKeys } from './keys';

const listLastsFor = 15_000;

export type NewTerminal = TerminalSize & {
  readonly nodeId: Node['id'];
  readonly directory?: string;
};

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

function withTerminal(list: TerminalList | undefined, opened: Terminal): TerminalList {
  const others = (list?.items ?? []).filter(({ id }) => id !== opened.id);
  return { items: [...others, opened] };
}

export function useOpenTerminal() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: terminalKeys.open,
    mutationFn: ({ nodeId, directory, columns, rows }: NewTerminal) =>
      unwrap(
        api.POST('/terminals', {
          body: { nodeId, columns, rows, ...(directory ? { directory } : {}) },
        }),
      ),
    onSuccess: async (opened) => {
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
      ignoreMissing(
        unwrap(api.DELETE('/terminals/{terminalId}', { params: { path: { terminalId } } })),
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: terminalKeys.list }),
  });
}
