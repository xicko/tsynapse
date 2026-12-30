import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import type { PhoneRoot, RootResult, RootState } from 'tsynapse-native';

import { useSingleMutation } from '@/queries/use-single-mutation';

import { serviceStateKey } from '../service-state';
import { problemOf } from '../wireless-adb/root-results';
import { wirelessAdbKey } from '../wireless-adb/wireless-adb-state';

export const rootIsOn = (root: RootState | null): boolean => root?.use === 'on';

const portStaysOpen = t`Root did not close the port of ADB. It closes when the phone restarts, and tsynapse does not open it again.`;

export function useRootRequest<Request>(
  name: string,
  send: (request: Request) => Promise<RootResult>,
  onDone: (request: Request) => void,
) {
  const queryClient = useQueryClient();
  const { mutate, isPending, data, isError } = useSingleMutation<RootResult, Request>({
    mutationKey: [name],
    mutationFn: send,
    onSuccess: (result, request) => {
      if (result === 'done') onDone(request);
    },
    onSettled: async () => {
      await queryClient.invalidateQueries({ queryKey: serviceStateKey });
      await queryClient.invalidateQueries({ queryKey: wirelessAdbKey });
    },
  });
  return { ask: mutate, isPending, result: isError ? ('failed' as const) : data };
}

export function useRootSwitch(root: PhoneRoot) {
  const turningOn = useRootRequest<undefined>('root-on', root.turnOn, () =>
    showToast({ title: t`tsynapse uses root now` }),
  );
  const turningOff = useRootRequest<undefined>('root-off', root.turnOff, () =>
    showToast({ title: t`tsynapse no longer uses root` }),
  );
  const isOffWithPort = turningOff.result !== undefined && turningOff.result !== 'done';
  const problem = turningOn.result && problemOf(turningOn.result);
  return {
    turnOn: () => turningOn.ask(undefined),
    turnOff: () => turningOff.ask(undefined),
    isAsking: turningOn.isPending,
    isPending: turningOn.isPending || turningOff.isPending,
    problem: isOffWithPort ? portStaysOpen : problem,
  };
}

export function useCodesSwitch(root: PhoneRoot) {
  const { ask, isPending, result } = useRootRequest<boolean>('root-codes', root.sendCodes, (on) =>
    showToast({
      title: on ? t`One-time codes reach the hub now` : t`One-time codes stay on this phone`,
    }),
  );
  return { ask, isPending, problem: result && problemOf(result) };
}
