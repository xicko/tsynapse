import type { Device, RunningProgram } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { confirm, showToast } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { deviceKeys } from '../keys';

export type Computer = Pick<Device, 'id' | 'hostsHub'>;
type Ending = Pick<RunningProgram, 'name'> & { readonly force: boolean };

const askToEnd = ({ name, processes }: RunningProgram, hostsHub = false) =>
  confirm({
    title: `End ${name}?`,
    message: [
      processes > 1 && `All ${processes} of its processes end.`,
      'What is not saved there can be lost.',
      hostsHub && 'The hub runs on this computer. If it needs this program, no device reaches it.',
    ]
      .filter(Boolean)
      .join(' '),
    confirmLabel: 'End',
    destroys: true,
  });

const askToForce = (name: string) =>
  confirm({
    title: `${name} is still running`,
    message: 'It may be waiting for an answer on its screen. By force it ends without saving.',
    confirmLabel: 'End by force',
    destroys: true,
  });

export function useEndProgram({ id: deviceId, hostsHub }: Computer) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutate, isPending } = useSingleMutation({
    mutationKey: deviceKeys.endProgram(deviceId),
    mutationFn: (body: Ending) =>
      unwrap(
        api.POST('/devices/{deviceId}/running-programs/stop', {
          params: { path: { deviceId } },
          body,
        }),
      ),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: deviceKeys.runningPrograms(deviceId) }),
  });

  const send = (ending: Ending) =>
    mutate(ending, {
      onSuccess: ({ left }) => void (left > 0 && goOn(ending)),
      onError: (error) => showFailure(`Could not end ${ending.name}`, error),
    });

  const goOn = async ({ name, force }: Ending) => {
    if (force) {
      showToast({ title: `${name} is still running`, message: 'It cannot be ended from here.' });
      return;
    }
    if (await askToForce(name)) send({ name, force: true });
  };

  const end = async (program: RunningProgram) => {
    if (await askToEnd(program, hostsHub)) send({ name: program.name, force: false });
  };

  return { end, isEnding: isPending };
}
