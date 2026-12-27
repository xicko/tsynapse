import { t } from '@lingui/core/macro';
import type { AdbPairingComputer } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { ChoiceGroup, Text } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';
import { FaceInChip } from '@/features/devices/face-in-chip';
import { sentence } from '@/features/nodes/capabilities';
import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { ObstacleLine } from './obstacle-line';

export type PairingChoice = {
  readonly computers: readonly AdbPairingComputer[];
  readonly computer: AdbPairingComputer | undefined;
  readonly gone: string | undefined;
  readonly error: unknown;
  readonly retry: () => void;
  readonly choose: (nodeId: string) => void;
};

export function usePairingChoice(deviceId: string): PairingChoice {
  const { api } = useHub();
  const [named, setNamed] = useState<AdbPairingComputer>();
  const { data, error, refetch } = useQuery({
    queryKey: remoteKeys.pairingComputers(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/adb/pair', { params: { path: { deviceId } }, signal })),
    staleTime: Infinity,
    gcTime: 0,
    refetchOnWindowFocus: 'always',
  });
  const computers = data?.items ?? [];
  if (!named && computers[0]) setNamed(computers[0]);
  const computer = computers.find(({ nodeId }) => nodeId === named?.nodeId);
  return {
    computers,
    computer,
    gone: computer ? undefined : named?.displayName,
    error,
    retry: () => void refetch(),
    choose: (nodeId) => setNamed(computers.find((one) => one.nodeId === nodeId)),
  };
}

function explain(computer: AdbPairingComputer | undefined, gone: string | undefined): string {
  if (computer)
    return t`Pairs ${{ computer: computer.displayName }} with this phone. It can control the phone then. To undo, remove it under Paired devices on the phone.`;
  if (gone !== undefined) return t`${gone} is not connected any more. Choose another computer.`;
  return t`Looking for your computers…`;
}

type PairingComputerProps = { readonly choice: PairingChoice; readonly busy?: boolean };

export function PairingComputer({ choice, busy = false }: PairingComputerProps) {
  const { computers, computer, gone, error, retry, choose } = choice;
  const { data: devices } = useDevices();
  if (!computer && error) {
    const text = sentence(failureMessage(error));
    return <ObstacleLine text={text} wayOut={{ label: t`Try again`, onPress: retry }} />;
  }
  return (
    <YStack gap="$3">
      {computers.length > (computer ? 1 : 0) ? (
        <ChoiceGroup
          label={t`Computer`}
          choices={computers.map(({ nodeId, displayName }) => ({
            value: nodeId,
            label: displayName,
            icon: <FaceInChip device={devices?.find(({ id }) => id === nodeId)} />,
          }))}
          selected={computer?.nodeId}
          disabled={busy}
          onSelect={choose}
        />
      ) : null}
      <Text fontSize="$2" color="$textMuted">
        {explain(computer, gone)}
      </Text>
    </YStack>
  );
}
