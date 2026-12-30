import { t } from '@lingui/core/macro';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { BottomSheet, Text } from '@tsynapse/ui';
import { SecretField } from '@tsynapse/ui/fields/secret-field';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';
import { QueryView } from '@/queries/query-view';

import { readAgain, useExplorerOf } from './explorer-queries';
import { explorerKeys } from './keys';
import { nameOfPlace } from './place-words';
import type { Place, ServerCheck, Servers } from './provider';
import { ServerKey } from './server-key';
import { toldAtTheServer } from './troubles';

const sheetId = 'server-key-sheet';

type OneServer = { readonly deviceId: string; readonly place: Place };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'server-key-sheet': SheetDefinition<{ payload: OneServer }>;
  }
}

type FormProps = OneServer & { readonly servers: Servers; readonly check: ServerCheck };

function KeyForm({ deviceId, place, servers, check }: FormProps) {
  const queryClient = useQueryClient();
  const [password, setPassword] = useState('');
  const form = useSheetForm({
    sheetId,
    fields: ['password'],
    failed: t`The key was not saved`,
  });
  const { fingerprint } = check;
  const trust = () =>
    void form.save(async () => {
      if (fingerprint === undefined) return undefined;
      const wish = { trustFingerprint: fingerprint, ...(password === '' ? {} : { password }) };
      await servers.change(deviceId, place.id, wish).catch((error: unknown) => {
        throw toldAtTheServer(error);
      });
      void readAgain(queryClient, deviceId);
      return { title: t`Key trusted`, message: nameOfPlace(place) };
    });
  return (
    <>
      {fingerprint === undefined ? (
        <Text>{t`The server shows no other key now.`}</Text>
      ) : (
        <>
          <ServerKey check={check} server={place.server ?? 'sftp'} />
          <SecretField
            label={t`Password`}
            hint={t`Type it again. The computer sends it to no new key by itself.`}
            value={password}
            error={form.problems.password}
            autoComplete="off"
            maxLength={1_024}
            onChangeText={(typed) => {
              setPassword(typed);
              form.forget('password');
            }}
          />
        </>
      )}
      <FormButtons
        submitLabel={fingerprint === undefined ? t`Close` : t`Trust this key`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={trust}
      />
    </>
  );
}

function KeyNow({ deviceId, place, servers }: Omit<FormProps, 'check'>) {
  const query = useQuery({
    queryKey: explorerKeys.serverKey(deviceId, place.id),
    queryFn: () => servers.check(deviceId, place.id, {}),
    staleTime: 0,
    gcTime: 0,
    retry: false,
    refetchOnWindowFocus: false,
  });
  return (
    <QueryView
      query={query}
      fits="content"
      loading={t`Asking the server for its key…`}
      failed={t`Could not read the key`}
    >
      {(check) => <KeyForm deviceId={deviceId} place={place} servers={servers} check={check} />}
    </QueryView>
  );
}

export function ServerKeySheet({ payload }: SheetProps<'server-key-sheet'>) {
  const { servers } = useExplorerOf(payload?.deviceId ?? '');
  return (
    <BottomSheet
      id={sheetId}
      title={t`Compare the key`}
      subtitle={payload && nameOfPlace(payload.place)}
    >
      {payload && servers ? <KeyNow {...payload} servers={servers} /> : null}
    </BottomSheet>
  );
}
