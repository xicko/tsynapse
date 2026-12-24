import type { Device } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { useTransferEngine } from '@/features/files/transfers/use-transfers';
import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { runMutation } from '@/queries/run-mutation';

import { deviceKeys } from '../keys';
import { agrees, needsAYes } from './ask-first';
import { failures, type PowerAction } from './power-words';
import { whatEnds } from './what-ends';

const answerLimit = 30_000;

export type ChangePower = (device: Device, action: PowerAction, force?: boolean) => void;

export function useChangePower(): ChangePower {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { store } = useTransferEngine();

  return (device, action, force = false) => {
    const { id, displayName, hostsHub } = device;
    if (queryClient.isMutating({ mutationKey: deviceKeys.power(id) }) > 0) return;
    runMutation(queryClient, {
      mutationKey: [...deviceKeys.power(id), action],
      mutationFn: async () => {
        const question = { device, action, force };
        if (needsAYes(question)) {
          const ends = await whatEnds(api, store.getState().transfers, id);
          if (!(await agrees(question, ends))) return;
        }
        await api.POST('/devices/{deviceId}/power', {
          params: { path: { deviceId: id } },
          body: {
            action,
            ...(force ? { force } : {}),
            ...(hostsHub ? { includingHub: true } : {}),
          },
          fetch: hubFetchWithin(answerLimit),
        });
        if (action === 'lock') showToast({ title: `${displayName} is locked` });
        await Promise.all([
          queryClient.invalidateQueries({ queryKey: deviceKeys.detail(id) }),
          queryClient.invalidateQueries({ queryKey: deviceKeys.list }),
        ]);
      },
      onError: (error: Error) => {
        showToast({
          title: isUnreachable(error) ? 'Not confirmed' : `${displayName} ${failures[action]}`,
          message: failureMessage(error),
          tone: 'error',
        });
      },
    });
  };
}
