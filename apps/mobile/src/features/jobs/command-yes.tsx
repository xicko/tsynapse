import { t } from '@lingui/core/macro';
import type { Job } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { Button, confirm, showToast, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useTrustRefusal } from '@/features/approvers/use-approvers';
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
      showToast({ title: t`${name} is allowed` });
    },
    onError: (error) => showFailure(t`${name} was not allowed`, error),
    onSettled: () => refreshJobs(queryClient),
  });
}

type CommandYesProps = { readonly job: Job; readonly computer: string };

export function CommandYes({ job, computer }: CommandYesProps) {
  const { mutate, isPending } = useAllowCommand(job);
  const refusal = useTrustRefusal();
  const { name } = job;
  const { line = '', folder } = job.parameters.command ?? {};
  const allow = async () => {
    const agreed = await confirm({
      title: t`Allow this command on ${computer}?`,
      message: folder ? [t`In ${folder}:`, line].join('\n\n') : line,
      confirmLabel: t`Allow`,
      icon: 'agree',
      because: 'access',
    });
    if (agreed && (await ownerAgrees(t`Allow ${name} on ${computer}`))) mutate();
  };
  return (
    <YStack gap="$2">
      <Text fontSize="$2" color="$warningText">
        {refusal ?? t`Made or changed on a computer. A phone or tablet has to allow it first.`}
      </Text>
      {refusal ? null : (
        <Button look="primary" self="flex-start" busy={isPending} onPress={() => void allow()}>
          {t`Allow`}
        </Button>
      )}
    </YStack>
  );
}
