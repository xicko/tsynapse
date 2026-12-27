import { plural, t } from '@lingui/core/macro';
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

const waitsThere = t`It may be waiting for an answer on its screen.`;

const askToEnd = ({ name, processes }: RunningProgram, hostsHub = false) =>
  confirm({
    title: t`End ${name}?`,
    message: [
      processes > 1 &&
        plural(processes, {
          one: 'All # of its processes end.',
          other: 'All # of its processes end.',
        }),
      t`What is not saved there can be lost.`,
      hostsHub && t`The hub runs on this computer. If it needs this program, it goes offline.`,
    ]
      .filter(Boolean)
      .join(' '),
    confirmLabel: t`End`,
    icon: 'power',
    because: 'lost',
  });

const askToForce = (name: string) =>
  confirm({
    title: t`${name} is still running`,
    message: t`${waitsThere} By force it ends without saving.`,
    confirmLabel: t`End by force`,
    icon: 'power',
    because: 'lost',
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
        showFailure(
          t`Could not end ${{ name: ending.name }}`,
          error,
          t`${{ name: ending.name }} may still run`,
        ),
    );

  const goOn = async ({ name, force }: Ending) => {
    if (force || !shown.current) {
      const message = force ? t`It cannot be ended from here.` : waitsThere;
      showToast({ title: t`${name} is still running`, message, tone: 'warning' });
      return;
    }
    if (await askToForce(name)) send({ name, force: true });
  };

  const end = async (program: RunningProgram) => {
    if (await askToEnd(program, hostsHub)) send({ name: program.name, force: false });
  };

  return { end, isEnding: isPending };
}
