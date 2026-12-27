import type { Job } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { Button, confirm, showToast, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { ownerAgrees } from '@/lock/authenticate';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { refreshJobs, storeJob } from './jobs-queries';
import { jobKeys } from './keys';

function useAllowCommand({ id, name, updatedAt }: Job) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: jobKeys.allow(id),
    mutationFn: () =>
      unwrap(
        api.PUT('/jobs/{jobId}/yes', { params: { path: { jobId: id } }, body: { updatedAt } }),
      ),
    onSuccess: async (job) => {
      await storeJob(queryClient, job);
      showToast({ title: `${name} is allowed` });
    },
    onError: (error) => showFailure(`${name} was not allowed`, error),
    onSettled: () => refreshJobs(queryClient),
  });
}

type CommandYesProps = { readonly job: Job; readonly computer: string };

export function CommandYes({ job, computer }: CommandYesProps) {
  const { mutate, isPending } = useAllowCommand(job);
  const { line = '', folder } = job.parameters.command ?? {};
  const allow = async () => {
    const agreed = await confirm({
      title: `Allow this command on ${computer}?`,
      message: folder ? `In ${folder}:\n\n${line}` : line,
      confirmLabel: 'Allow',
      icon: 'agree',
    });
    if (agreed && (await ownerAgrees(`Allow ${job.name} on ${computer}`))) mutate();
  };
  return (
    <YStack gap="$2">
      <Text role="status" fontSize="$2" color="$warningText">
        It was made or changed on a computer, so it does not run before a phone or tablet allows it.
      </Text>
      <Button look="primary" self="flex-start" busy={isPending} onPress={() => void allow()}>
        Allow
      </Button>
    </YStack>
  );
}
