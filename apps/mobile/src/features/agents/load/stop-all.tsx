import { plural, t } from '@lingui/core/macro';
import type { StoppedAgents } from '@tsynapse/api';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Power } from '@tamagui/lucide-icons';
import { Button, confirm, showToast } from '@tsynapse/ui';

import { inOneLine } from '@/features/devices/names';
import { failureMessage } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { hubNeedsUpdate } from '@/hub/needs-update';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { useComputers } from '../use-computers';

const stoppingLimit = 60_000;

export function StopAllButton() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { nameOf } = useComputers();

  const tell = ({ stopped, unconfirmed }: StoppedAgents) => {
    const names = inOneLine(unconfirmed.map(nameOf));
    const title =
      stopped === 0
        ? t`No agent was at work`
        : plural(stopped, { one: '# agent was stopped', other: '# agents were stopped' });
    if (unconfirmed.length === 0) {
      showToast({ title });
      return;
    }
    showToast({
      title,
      message: plural(unconfirmed.length, {
        one: `${names} did not confirm it. Its agents stop as soon as it connects.`,
        other: `${names} did not confirm it. Their agents stop as soon as they connect.`,
      }),
      tone: 'error',
    });
  };

  const { mutate, isPending } = useMutation({
    mutationKey: agentKeys.stopAll,
    mutationFn: () => unwrap(api.POST('/agents/stop', { fetch: hubFetchWithin(stoppingLimit) })),
    onSuccess: tell,
    onError: (error) =>
      showToast(
        isMissing(error)
          ? { ...hubNeedsUpdate, tone: 'error' }
          : { title: t`Could not stop all agents`, message: failureMessage(error), tone: 'error' },
      ),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.sessions });
      void queryClient.invalidateQueries({ queryKey: agentKeys.load });
    },
  });

  const ask = async () => {
    const isSure = await confirm({
      title: t`Stop all agents?`,
      message: t`Their work ends immediately on all computers. A message starts one again. Schedules still start new ones.`,
      confirmLabel: t`Stop all`,
      icon: 'power',
      because: 'lost',
    });
    if (isSure) mutate();
  };

  return (
    <Button
      look="outline"
      minH="$true"
      icon={Power}
      busy={isPending}
      aria-haspopup="dialog"
      onPress={() => void ask()}
    >
      {t`Stop all agents…`}
    </Button>
  );
}
