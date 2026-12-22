import type { Device } from '@tsynapse/api';
import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { Power } from '@tamagui/lucide-icons';
import { showToast } from '@tsynapse/ui';
import { Button, Spinner, YStack } from 'tamagui';

import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';

import { deviceKeys } from './keys';
import { Problem } from './problem';

const wakeLimit = 20_000;

type WakeButtonProps = {
  readonly device: Pick<Device, 'id' | 'displayName'>;
  readonly onWoken?: () => void;
};

export function WakeButton({ device: { id, displayName }, onWoken }: WakeButtonProps) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = deviceKeys.wake(id);
  const waking = useIsMutating({ mutationKey }) > 0;
  const { mutate, error } = useMutation({
    mutationKey,
    mutationFn: async () => {
      await api.POST('/devices/{deviceId}/wake', {
        params: { path: { deviceId: id } },
        fetch: hubFetchWithin(wakeLimit),
      });
    },
    onSuccess: () =>
      showToast({ title: `Waking ${displayName}`, message: 'It can take 30 to 60 seconds.' }),
    onError: (failure) =>
      showToast({
        title: isUnreachable(failure) ? 'Wake not confirmed' : `Could not wake ${displayName}`,
        message: failureMessage(failure),
        tone: 'error',
      }),
  });

  const wake = () => {
    if (queryClient.isMutating({ mutationKey }) === 0) mutate(undefined, { onSuccess: onWoken });
  };

  return (
    <YStack gap="$1">
      <Button
        justify="flex-start"
        icon={waking ? <Spinner size="small" color="$color" /> : Power}
        disabled={waking}
        aria-disabled={waking}
        aria-busy={waking}
        onPress={wake}
      >
        {waking ? 'Waking…' : 'Wake on LAN'}
      </Button>
      <Problem message={error ? failureMessage(error) : undefined} />
    </YStack>
  );
}
