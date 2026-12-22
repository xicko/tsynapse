import type { AdbResult } from '@tsynapse/api';
import {
  useMutation,
  useMutationState,
  useQueryClient,
  type MutationStatus,
  type QueryClient,
} from '@tanstack/react-query';

import { failureMessage } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { remoteLimit } from './limits';

export const keptCommands = 30;

type CommandRequest = {
  readonly text: string;
  readonly words: readonly string[];
  readonly controller: AbortController;
};

export type CommandRun = {
  readonly id: number;
  readonly text: string;
  readonly startedAt: number;
  readonly status: MutationStatus;
  readonly result: AdbResult | undefined;
  readonly problem: string | undefined;
  readonly controller: AbortController;
};

function problemOf(error: unknown, { controller }: CommandRequest): string | undefined {
  if (!error) return undefined;
  return controller.signal.aborted ? 'Stopped before it finished.' : failureMessage(error);
}

function forgetSettled(queryClient: QueryClient, deviceId?: string, kept = 0) {
  const cache = queryClient.getMutationCache();
  const mutationKey =
    deviceId === undefined ? remoteKeys.commands : remoteKeys.deviceCommands(deviceId);
  const settled = cache.findAll({
    mutationKey,
    predicate: ({ state }) => state.status !== 'pending',
  });
  const dropped = Math.max(0, settled.length - kept);
  for (const mutation of settled.slice(0, dropped)) cache.remove(mutation);
}

export function useCommands(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = remoteKeys.deviceCommands(deviceId);

  const { mutate } = useMutation({
    mutationKey,
    gcTime: Infinity,
    mutationFn: ({ words, controller }: CommandRequest) =>
      unwrap(
        api.POST('/devices/{deviceId}/adb/commands', {
          params: { path: { deviceId } },
          body: { arguments: words },
          signal: controller.signal,
          fetch: hubFetchWithin(remoteLimit),
        }),
      ),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: remoteKeys.connections }),
  });

  const runs = useMutationState({
    filters: { mutationKey },
    select: ({ mutationId, state }): CommandRun => {
      const request = state.variables as CommandRequest;
      return {
        id: mutationId,
        text: request.text,
        startedAt: state.submittedAt,
        status: state.status,
        result: state.data as AdbResult | undefined,
        problem: problemOf(state.error, request),
        controller: request.controller,
      };
    },
  });

  return {
    runs,
    run: (text: string, words: readonly string[]) => {
      forgetSettled(queryClient, undefined, keptCommands - 1);
      mutate({ text, words, controller: new AbortController() });
    },
    clear: () => forgetSettled(queryClient, deviceId),
  };
}
