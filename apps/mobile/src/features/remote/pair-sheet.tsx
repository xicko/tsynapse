import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import type { AdbPairingComputer, Device, PairAdbInputBody } from '@tsynapse/api';
import { Link2 } from '@tamagui/lucide-icons';
import { BottomSheet, ChoiceGroup, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text, View, XStack, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useDevice } from '@/features/devices/devices-queries';
import { sentence } from '@/features/nodes/capabilities';
import { failureMessage } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { connectLimit } from './limits';
import { ObstacleLine } from './obstacle-line';
import { kindOf } from './obstacles';
import { Steps } from './steps';

const sheetId = 'adb-pair-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'adb-pair-sheet': SheetDefinition<{
      payload: { readonly deviceId: string; readonly onPaired?: (() => void) | undefined };
    }>;
  }
}

const codeIn = (typed: string) => /^\d{6}$/.exec(typed.replace(/\s/g, ''))?.[0];

function portIn(typed: string): number | undefined {
  const port = Number(/(?:^|:)(\d{1,5})$/.exec(typed.trim())?.[1]);
  return port >= 1 && port <= 65_535 ? port : undefined;
}

function usePairingComputers(deviceId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: remoteKeys.pairingComputers(deviceId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/devices/{deviceId}/adb/pair', { params: { path: { deviceId } }, signal })),
    select: ({ items }): readonly AdbPairingComputer[] => items,
    staleTime: Infinity,
    gcTime: 0,
  });
}

function usePairing(deviceId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: remoteKeys.pair(deviceId),
    mutationFn: (body: PairAdbInputBody) =>
      unwrap(
        api.POST('/devices/{deviceId}/adb/pair', {
          params: { path: { deviceId } },
          body,
          fetch: hubFetchWithin(connectLimit),
        }),
      ),
    onError: (error) => {
      if (kindOf(error) !== 'no-computer') return;
      void queryClient.invalidateQueries({ queryKey: remoteKeys.pairingComputers(deviceId) });
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: remoteKeys.connections }),
  });
}

const half = { grow: 1, shrink: 1, flexBasis: 0, minW: 0 } as const;

type PairingComputerProps = {
  readonly computers: readonly AdbPairingComputer[] | undefined;
  readonly named: AdbPairingComputer | undefined;
  readonly error: unknown;
  readonly busy: boolean;
  readonly onRetry: () => void;
  readonly onChoose: (nodeId: string) => void;
};

function PairingComputer({
  computers = [],
  named,
  error,
  busy,
  onRetry,
  onChoose,
}: PairingComputerProps) {
  if (!named && error) {
    const text = sentence(failureMessage(error));
    return <ObstacleLine text={text} wayOut={{ label: 'Try again', onPress: onRetry }} />;
  }
  return (
    <YStack gap="$3" pt="$4">
      {computers.length > 1 ? (
        <ChoiceGroup
          label="Computer"
          choices={computers.map(({ nodeId, displayName }) => ({
            value: nodeId,
            label: displayName,
          }))}
          selected={named?.nodeId}
          disabled={busy}
          onSelect={onChoose}
        />
      ) : null}
      <Text fontSize="$2" color="$textMuted">
        {named
          ? `Pairs ${named.displayName} with this phone. It can control the phone then. To undo, remove it under Paired devices on the phone.`
          : 'Looking for your computers…'}
      </Text>
    </YStack>
  );
}

type PairFormProps = {
  readonly device: Device;
  readonly onPaired: (() => void) | undefined;
};

function PairForm({ device, onPaired }: PairFormProps) {
  const { data: computers, error: unlisted, refetch } = usePairingComputers(device.id);
  const { mutateAsync } = usePairing(device.id);
  const [chosenId, setChosenId] = useState<string>();
  const [code, setCode] = useState('');
  const [port, setPort] = useState('');
  const form = useSheetForm({ sheetId, fields: ['code', 'port'], failed: 'Not paired' });

  const computer = computers?.find(({ nodeId }) => nodeId === chosenId) ?? computers?.[0];

  const pair = () => {
    if (!computer) return;
    const { nodeId, displayName } = computer;
    setChosenId(nodeId);
    const wanted = { code: codeIn(code), port: portIn(port) };
    if (wanted.code === undefined || wanted.port === undefined) {
      form.report({
        ...(wanted.code === undefined ? { code: 'Enter the 6 digits.' } : {}),
        ...(wanted.port === undefined ? { port: 'Enter the number after the colon.' } : {}),
      });
      return;
    }
    const answer = { nodeId, code: wanted.code, port: wanted.port };
    void form.save(async () => {
      const { inItsNetwork } = await mutateAsync(answer);
      onPaired?.();
      const way = inItsNetwork ? ', in its own network' : '';
      return { title: `${displayName} is paired`, message: `With ${device.displayName}${way}` };
    });
  };

  return (
    <>
      <SheetScroll>
        <Steps
          title={`On ${device.displayName}`}
          steps={[
            'Open Developer options, then Wireless debugging, and turn it on.',
            'Press "Pair device with pairing code", and leave that window open.',
            'Type the code and the number after the colon from that window, not from the page before.',
          ]}
        />
        <XStack gap="$3" pt="$4">
          <View {...half}>
            <TextField
              label="Code"
              placeholder="6 digits"
              inputMode="numeric"
              maxLength={7}
              autoComplete="off"
              autoCorrect={false}
              value={code}
              error={form.problems.code}
              onChangeText={(text) => {
                setCode(text);
                form.forget('code');
              }}
            />
          </View>
          <View {...half}>
            <TextField
              label="Port"
              placeholder="After the colon"
              inputMode="numeric"
              autoComplete="off"
              autoCorrect={false}
              value={port}
              error={form.problems.port}
              onChangeText={(text) => {
                setPort(text);
                form.forget('port');
              }}
              onSubmitEditing={pair}
            />
          </View>
        </XStack>
        <PairingComputer
          computers={computers}
          named={computer}
          error={unlisted}
          busy={form.busy}
          onRetry={() => void refetch()}
          onChoose={setChosenId}
        />
      </SheetScroll>
      <FormButtons
        submitLabel="Pair"
        busyLabel="Pairing…"
        icon={Link2}
        busy={form.busy}
        disabled={!computer}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={pair}
      />
    </>
  );
}

export function AdbPairSheet({ payload }: SheetProps<'adb-pair-sheet'>) {
  const { data: device } = useDevice(payload?.deviceId ?? '');
  return (
    <BottomSheet id={sheetId} title="Pair this phone" subtitle={device?.displayName}>
      {device ? <PairForm device={device} onPaired={payload?.onPaired} /> : null}
    </BottomSheet>
  );
}
