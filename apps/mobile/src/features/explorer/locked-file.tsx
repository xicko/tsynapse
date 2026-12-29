import { t } from '@lingui/core/macro';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { YStack } from 'tamagui';

import { Notice } from '@/components/notice';
import { AskPhoneButton } from '@/features/approvers/ask-phone-button';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { readAgain } from './explorer-queries';

export function LockedFile({ deviceId }: { readonly deviceId: string }) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const { mutate, isPending } = useMutation({
    mutationFn: () => unwrap(api.POST('/explorer/permissions', { body: { deviceId } })),
    onError: (error) => showFailure(t`The file stays closed`, error),
    onSettled: () => readAgain(queryClient, deviceId),
  });
  return (
    <YStack gap="$2">
      <Notice
        title={t`Your phone has to approve this file`}
        message={t`It can hold a key or a login. An approval counts for one hour, for every file of that computer.`}
      />
      <AskPhoneButton wasSent={false} busy={isPending} disabled={isPending} onPress={mutate} />
    </YStack>
  );
}
