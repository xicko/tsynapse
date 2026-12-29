import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { BottomSheet } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { readAgain, useExplorerOf } from './explorer-queries';
import { nameOfPlace } from './place-words';
import type { Place, ServerCheck, Servers } from './provider';
import { changeOf, newServer, wishOf, type ServerDraft } from './server-draft';
import {
  LoginFields,
  NameField,
  NewServerFields,
  type FieldOfServer,
  type FieldsProps,
} from './server-fields';
import { ServerKey } from './server-key';
import { codeOf, toldAtTheServer } from './troubles';

const sheetId = 'server-sheet';

type NewServer = { readonly deviceId: string; readonly computer: string };
type KnownServer = { readonly deviceId: string; readonly place: Place };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'server-sheet': SheetDefinition<{ payload: NewServer | KnownServer }>;
  }
}

const fields = ['folder', 'host', 'login', 'name', 'password', 'port'] as const;

function KnownServerFields(props: FieldsProps) {
  return (
    <>
      <NameField {...props} />
      <LoginFields {...props} hint={t`What you leave empty stays as it is.`} />
    </>
  );
}

type FormProps = {
  readonly deviceId: string;
  readonly place: Place | undefined;
  readonly servers: Servers;
};

function ServerForm({ deviceId, place, servers }: FormProps) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState<ServerDraft>({ ...newServer, name: place?.name ?? '' });
  const [check, setCheck] = useState<ServerCheck>();
  const [trusted, setTrusted] = useState<string>();
  const form = useSheetForm<FieldOfServer>({
    sheetId,
    fields,
    failed: place ? t`The server was not changed` : t`The server was not added`,
  });

  const change = (part: Partial<ServerDraft>, ...changed: readonly FieldOfServer[]) => {
    setDraft((before) => ({ ...before, ...part }));
    form.forget(...changed);
    if (changed.includes('host')) setTrusted(undefined);
  };

  const connect = async (trustFingerprint: string | undefined): Promise<Place> => {
    const typed = place ? changeOf(draft) : wishOf(draft);
    const wish = trustFingerprint === undefined ? typed : { ...typed, trustFingerprint };
    try {
      return await (place ? servers.change(deviceId, place.id, wish) : servers.add(deviceId, wish));
    } catch (error) {
      if (codeOf(error) === 'changed-key') {
        const shown = await servers.check(deviceId, place?.id, typed);
        setCheck(shown.fingerprint === undefined ? undefined : shown);
      } else setCheck(undefined);
      throw toldAtTheServer(error);
    }
  };
  const save = (trustFingerprint = trusted) => {
    if (!place && draft.address.trim() === '') {
      form.report({ host: t`Enter an address.` });
      return;
    }
    setTrusted(trustFingerprint);
    void form.save(async () => {
      const kept = await connect(trustFingerprint);
      void readAgain(queryClient, deviceId);
      return { title: place ? t`Server changed` : t`Server added`, message: nameOfPlace(kept) };
    });
  };
  const back = () => {
    setCheck(undefined);
    form.report({});
  };

  if (check) {
    return (
      <>
        <ServerKey check={check} />
        <FormButtons
          submitLabel={t`Trust this key`}
          icon="agree"
          busy={form.busy}
          onCancel={back}
          onSubmit={() => save(check.fingerprint)}
        />
      </>
    );
  }
  const Fields = place ? KnownServerFields : NewServerFields;
  return (
    <>
      <Fields draft={draft} problems={form.problems} onChange={change} />
      <FormButtons
        submitLabel={place ? t`Save` : t`Add`}
        icon={place ? 'agree' : 'add'}
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={() => save()}
      />
    </>
  );
}

export function ServerSheet({ payload }: SheetProps<'server-sheet'>) {
  const { servers } = useExplorerOf(payload?.deviceId ?? '');
  const place = payload && 'place' in payload ? payload.place : undefined;
  const connects =
    payload && 'computer' in payload ? t`${{ computer: payload.computer }} connects to it` : '';
  return (
    <BottomSheet
      id={sheetId}
      title={place ? t`Change the server` : t`Add a server`}
      subtitle={place ? nameOfPlace(place) : connects}
    >
      {payload && servers ? (
        <ServerForm deviceId={payload.deviceId} place={place} servers={servers} />
      ) : null}
    </BottomSheet>
  );
}
