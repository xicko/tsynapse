import { useMutation, useQueryClient } from '@tanstack/react-query';
import type { Device, PairAdbInputBody } from '@tsynapse/api';
import { Link2 } from '@tamagui/lucide-icons';
import { BottomSheet, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { View, XStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
import { SheetScroll } from '@/components/sheet-scroll';
import { useSheetForm } from '@/components/use-sheet-form';
import { useDevice } from '@/features/devices/devices-queries';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { remoteKeys } from './keys';
import { connectLimit } from './limits';
import { kindOf } from './obstacles';
import { PairingComputer, usePairingChoice } from './pairing-computer';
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

type PairFormProps = {
  readonly device: Device;
  readonly onPaired: (() => void) | undefined;
};

function PairForm({ device, onPaired }: PairFormProps) {
  const choice = usePairingChoice(device.id);
  const { mutateAsync } = usePairing(device.id);
  const [code, setCode] = useState('');
  const [port, setPort] = useState('');
  const form = useSheetForm({ sheetId, fields: ['code', 'port'], failed: 'Not paired' });

  const { computer } = choice;

  const pair = () => {
    if (!computer) return;
    const { nodeId, displayName } = computer;
    choice.choose(nodeId);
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
        <View pt="$4">
          <PairingComputer choice={choice} busy={form.busy} />
        </View>
      </SheetScroll>
      <FormButtons
        submitLabel="Pair"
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
