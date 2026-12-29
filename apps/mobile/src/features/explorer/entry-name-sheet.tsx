import { t } from '@lingui/core/macro';
import { useQueryClient } from '@tanstack/react-query';
import { BottomSheet, TextField } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { FormButtons } from '@/components/form-buttons';
import { useSheetForm } from '@/components/use-sheet-form';

import { readAgain, useExplorerOf } from './explorer-queries';
import type { Spot } from './spot';
import { toldAtTheName } from './troubles';

const sheetId = 'entry-name-sheet';
const longestName = 255;

type NamedSpot = { readonly at: Spot; readonly name?: string };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'entry-name-sheet': SheetDefinition<{ payload: NamedSpot }>;
  }
}

function NameForm({ at, name: before }: NamedSpot) {
  const isNew = before === undefined;
  const [typed, setTyped] = useState(before ?? '');
  const queryClient = useQueryClient();
  const { changes } = useExplorerOf(at.deviceId);
  const form = useSheetForm({
    sheetId,
    fields: ['name'],
    failed: isNew ? t`The folder was not created` : t`The name was not saved`,
  });

  const save = () => {
    const name = typed.trim();
    if (!name) {
      form.report({ name: t`Enter a name.` });
      return;
    }
    if (name === before || !changes) {
      form.cancel();
      return;
    }
    void form.save(async () => {
      const work = isNew ? changes.makeFolder : changes.rename;
      const made = await work(at, name).catch((error: unknown) => {
        throw toldAtTheName(error);
      });
      void readAgain(queryClient, at.deviceId);
      return { title: isNew ? t`Folder created` : t`Renamed`, message: made.name };
    });
  };

  return (
    <>
      <TextField
        label={t`Name`}
        value={typed}
        error={form.problems.name}
        maxLength={longestName}
        autoCapitalize={isNew ? 'sentences' : 'none'}
        autoComplete="off"
        autoCorrect={false}
        returnKeyType="done"
        onChangeText={(text) => {
          setTyped(text);
          form.forget('name');
        }}
        onSubmitEditing={save}
      />
      <FormButtons
        submitLabel={isNew ? t`Create` : t`Save`}
        icon="agree"
        busy={form.busy}
        problem={form.formProblem}
        onCancel={form.cancel}
        onSubmit={save}
      />
    </>
  );
}

export function EntryNameSheet({ payload }: SheetProps<'entry-name-sheet'>) {
  return (
    <BottomSheet
      id={sheetId}
      title={payload?.name === undefined ? t`New folder` : t`Rename`}
      subtitle={payload?.name}
    >
      {payload ? <NameForm {...payload} /> : null}
    </BottomSheet>
  );
}
