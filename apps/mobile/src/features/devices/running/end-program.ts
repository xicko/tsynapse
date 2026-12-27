import { plural } from '@lingui/core/macro';
import type { Device, RunningProgram } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { confirm, showToast } from '@tsynapse/ui';

import { useStillShown } from '@/components/use-still-shown';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { deviceKeys } from '../keys';

export type Computer = Pick<Device, 'id' | 'hostsHub'>;
type Ending = Pick<RunningProgram, 'name'> & { readonly force: boolean };

const waitsThere = 'It may be waiting for an answer on its screen.';

const askToEnd = ({ name, processes }: RunningProgram, hostsHub = false) =>
  confirm({
    title: `End ${name}?`,
    message: [
      processes > 1 &&
        plural(processes, {
          one: 'All # of its processes end.',
          other: 'All # of its processes end.',
        }),
      'What is not saved there can be lost.',
      hostsHub && 'The hub runs on this computer. If it needs this program, it goes offline.',
    ]
      .filter(Boolean)
      .join(' '),
    confirmLabel: 'End',
    icon: 'power',
    destroys: true,
  });

const askToForce = (name: string) =>
  confirm({
    title: `${name} is still running`,
    message: `${waitsThere} By force it ends without saving.`,
    confirmLabel: 'End by force',
    icon: 'power',
    destroys: true,
  });

export function useEndProgram({ id: deviceId, hostsHub }: Computer) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const shown = useStillShown();
  const { mutateOnce, isPending } = useSingleMutation({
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
    void mutateOnce(ending)?.then(
      ({ left }) => void (left > 0 && goOn(ending)),
      (error: unknown) =>
        showFailure(`Could not end ${ending.name}`, error, `${ending.name} may still run`),
    );

  const goOn = async ({ name, force }: Ending) => {
    if (force || !shown.current) {
      const message = force ? 'It cannot be ended from here.' : waitsThere;
      showToast({ title: `${name} is still running`, message, tone: 'warning' });
      return;
    }
    if (await askToForce(name)) send({ name, force: true });
  };

  const end = async (program: RunningProgram) => {
    if (await askToEnd(program, hostsHub)) send({ name: program.name, force: false });
  };

  return { end, isEnding: isPending };
}
