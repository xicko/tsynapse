import type { Api, Device } from '@tsynapse/api';
import {
  useIsMutating,
  useMutation,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { runMutation } from '@/queries/run-mutation';

import { deviceKeys } from './keys';
import { wakeResultOf } from './wake-result';

const wakeLimit = 20_000;

export type Sleeper = Pick<Device, 'id' | 'displayName' | 'lastWake' | 'wakeHelp'>;

function quietWakeOptions(api: Api, queryClient: QueryClient, id: string) {
  return {
    mutationKey: deviceKeys.wake(id),
    mutationFn: async () => {
      await api.POST('/devices/{deviceId}/wake', {
        params: { path: { deviceId: id } },
        fetch: hubFetchWithin(wakeLimit),
      });
    },
    onSuccess: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: deviceKeys.detail(id) }),
        queryClient.invalidateQueries({ queryKey: deviceKeys.list }),
      ]),
  };
}

function wakeOptions(api: Api, queryClient: QueryClient, { id, displayName }: Sleeper) {
  const quiet = quietWakeOptions(api, queryClient, id);
  return {
    ...quiet,
    onSuccess: () => {
      showToast({ title: `Waking ${displayName}`, message: 'It can take up to 3 minutes.' });
      return quiet.onSuccess();
    },
    onError: (failure: Error) => {
      showToast({
        title: isUnreachable(failure) ? 'Wake not confirmed' : `Could not wake ${displayName}`,
        message: failureMessage(failure),
        tone: 'error',
      });
    },
  };
}

export function useQuietWaker() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return (deviceId: string, onError: (failure: Error) => void) =>
    runMutation(queryClient, { ...quietWakeOptions(api, queryClient, deviceId), onError });
}

export function useWaker() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return {
    wake: (device: Sleeper) => runMutation(queryClient, wakeOptions(api, queryClient, device)),
    isWaking: (device: Sleeper) => wakeResultOf(device)?.open === true,
  };
}

export function useWake(device: Sleeper) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const options = wakeOptions(api, queryClient, device);
  const { mutationKey } = options;
  const sending = useIsMutating({ mutationKey }) > 0;
  const { mutate, error } = useMutation(options);
  const result = error ? undefined : wakeResultOf(device);

  const wake = () => {
    if (queryClient.isMutating({ mutationKey }) === 0) mutate();
  };

  return { wake, sending, waking: sending || result?.open === true, result, error };
}
