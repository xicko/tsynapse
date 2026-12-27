import { t } from '@lingui/core/macro';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import type { Device, PairAdbInputBody } from '@tsynapse/api';

import { BottomSheet, TextField } from '@tsynapse/ui';
import { CodeField } from '@tsynapse/ui/fields/code-field';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';
import { View, YStack } from 'tamagui';

import { FormButtons } from '@/components/form-buttons';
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

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'adb-pair-sheet': SheetDefinition<{
      payload: { readonly deviceId: string; readonly onPaired?: (() => void) | undefined };
    }>;
  }
}

const digits = 6;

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

type PairFormProps = {
  readonly device: Device;
  readonly onPaired: (() => void) | undefined;
};

function PairForm({ device, onPaired }: PairFormProps) {
  const choice = usePairingChoice(device.id);
  const { mutateAsync } = usePairing(device.id);
  const [code, setCode] = useState('');
  const [port, setPort] = useState('');
  const form = useSheetForm({ sheetId, fields: ['code', 'port'], failed: t`Not paired` });

  const { computer } = choice;

  const pair = () => {
    if (!computer) return;
    const { nodeId, displayName } = computer;
    const isWhole = code.length === digits;
    const wantedPort = portIn(port);
    if (!isWhole || wantedPort === undefined) {
      form.report({
        ...(isWhole ? {} : { code: t`Enter the ${digits} digits.` }),
        ...(wantedPort === undefined ? { port: t`Enter the number after the colon.` } : {}),
      });
      return;
    }
    const answer = { nodeId, code, port: wantedPort };
    void form.save(async () => {
      const { inItsNetwork } = await mutateAsync(answer);
      onPaired?.();
      const phone = device.displayName;
      return {
        title: t`${displayName} is paired`,
        message: inItsNetwork ? t`With ${phone}, in its own network` : t`With ${phone}`,
      };
    });
  };

  return (
    <>
      <Steps
        title={t`On ${{ phone: device.displayName }}`}
        steps={[
          t`Open Developer options, then Wireless debugging, and turn it on.`,
          t`Press "Pair device with pairing code", and leave that window open.`,
          t`Type the code and the number after the colon from that window, not from the page before.`,
        ]}
      />
      <YStack gap="$4" pt="$4">
        <CodeField
          label={t`Code`}
          digits={digits}
          value={code}
          error={form.problems.code}
          onChange={(typed) => {
            setCode(typed);
            form.forget('code');
          }}
        />
        <TextField
          label={t`Port`}
          placeholder={t`After the colon`}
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
      </YStack>
      <View pt="$4">
        <PairingComputer choice={choice} busy={form.busy} />
      </View>
      <FormButtons
        submitLabel={t`Pair`}
        icon="connect"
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
    <BottomSheet id={sheetId} title={t`Pair this phone`} subtitle={device?.displayName}>
      {device ? <PairForm device={device} onPaired={payload?.onPaired} /> : null}
    </BottomSheet>
  );
}
