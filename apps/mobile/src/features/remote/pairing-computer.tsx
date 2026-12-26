import type { AdbPairingComputer } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { ChoiceGroup } from '@tsynapse/ui';
import { useState } from 'react';
import { Text, YStack } from 'tamagui';

import { sentence } from '@/features/nodes/capabilities';
import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { ObstacleLine } from './obstacle-line';

export type PairingChoice = {
  readonly computers: readonly AdbPairingComputer[];
  readonly computer: AdbPairingComputer | undefined;
  readonly error: unknown;
  readonly retry: () => void;
  readonly choose: (nodeId: string) => void;
};

export function usePairingChoice(deviceId: string): PairingChoice {
  const { api } = useHub();
  const [chosenId, setChosenId] = useState<string>();
  const { data, error, refetch } = useQuery({
    queryKey: remoteKeys.pairingComputers(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/adb/pair', { params: { path: { deviceId } }, signal })),
    staleTime: Infinity,
    gcTime: 0,
    refetchOnWindowFocus: 'always',
  });
  const computers = data?.items ?? [];
  return {
    computers,
    computer: computers.find(({ nodeId }) => nodeId === chosenId) ?? computers[0],
    error,
    retry: () => void refetch(),
    choose: setChosenId,
  };
}

type PairingComputerProps = { readonly choice: PairingChoice; readonly busy?: boolean };

export function PairingComputer({ choice, busy = false }: PairingComputerProps) {
  const { computers, computer, error, retry, choose } = choice;
  if (!computer && error) {
    const text = sentence(failureMessage(error));
    return <ObstacleLine text={text} wayOut={{ label: 'Try again', onPress: retry }} />;
  }
  return (
    <YStack gap="$3">
      {computers.length > 1 ? (
        <ChoiceGroup
          label="Computer"
          choices={computers.map(({ nodeId, displayName }) => ({
            value: nodeId,
            label: displayName,
          }))}
          selected={computer?.nodeId}
          disabled={busy}
          onSelect={choose}
        />
      ) : null}
      <Text fontSize="$2" color="$textMuted">
        {computer
          ? `Pairs ${computer.displayName} with this phone. It can control the phone then. To undo, remove it under Paired devices on the phone.`
          : 'Looking for your computers…'}
      </Text>
    </YStack>
  );
}
