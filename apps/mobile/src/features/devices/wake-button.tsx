import type { Device } from '@tsynapse/api';
import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query';
import { Power } from '@tamagui/lucide-icons';
import { showToast } from '@tsynapse/ui';
import { Button, Spinner, Text, YStack } from 'tamagui';

import { failureMessage, isUnreachable } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';

import { deviceKeys } from './keys';
import { Problem } from './problem';
import { wakeResultOf } from './wake-result';

const wakeLimit = 20_000;

type WakeButtonProps = {
  readonly device: Pick<Device, 'id' | 'displayName' | 'lastWake'>;
};

export function WakeButton({ device }: WakeButtonProps) {
  const { id, displayName } = device;
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = deviceKeys.wake(id);
  const sending = useIsMutating({ mutationKey }) > 0;
  const { mutate, error } = useMutation({
    mutationKey,
    mutationFn: async () => {
      await api.POST('/devices/{deviceId}/wake', {
        params: { path: { deviceId: id } },
        fetch: hubFetchWithin(wakeLimit),
      });
    },
    onSuccess: () => {
      showToast({ title: `Waking ${displayName}`, message: 'It can take up to 3 minutes.' });
      return queryClient.invalidateQueries({ queryKey: deviceKeys.detail(id) });
    },
    onError: (failure) =>
      showToast({
        title: isUnreachable(failure) ? 'Wake not confirmed' : `Could not wake ${displayName}`,
        message: failureMessage(failure),
        tone: 'error',
      }),
  });
  const result = error ? undefined : wakeResultOf(device);
  const waking = sending || result?.open === true;

  const wake = () => {
    if (queryClient.isMutating({ mutationKey }) === 0) mutate();
  };

  return (
    <YStack>
      <Row
        title={waking ? 'Waking…' : 'Wake on LAN'}
        icon={Power}
        busy={waking}
        trailing={null}
        onPress={wake}
      />
      <Problem message={error ? failureMessage(error) : undefined} />
      {result && !sending ? (
        <Text fontSize="$2" color={result.failed ? '$red9' : '$color11'}>
          {result.text}
        </Text>
      ) : null}
    </YStack>
  );
}
